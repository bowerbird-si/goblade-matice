package matice

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// GenerateFile implements PHP's matice:generate. Pass true for the default
// export or false for PHP's --no-export. It returns the generated file path.
func (m Matice) GenerateFile(export bool) (string, error) {
	root, path, err := m.output()
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrWrite, err)
	}
	defer root.Close()
	all, err := m.Translations(nil, Restrictions{})
	if err != nil {
		return "", err
	}
	body := header + object(m.locale, m.fallback, all.tree, export) + "\n"
	if err := atomicWrite(root, path, body); err != nil {
		return "", fmt.Errorf("%w: %w", ErrWrite, err)
	}
	return m.config.GenerateTranslationsPath, nil
}

func (m Matice) output() (*os.Root, string, error) {
	base, target := m.config.OutputRoot, m.config.GenerateTranslationsPath
	if base == "" || target == "" {
		return nil, "", errors.New("configure the output root and generated file path")
	}
	// Reject explicit parent traversals below the configured output root while
	// allowing a relative OutputRoot such as "../app" produced by NewConfig.
	suffix := target
	cleanBase := filepath.Clean(base)
	if trimmed, ok := strings.CutPrefix(target, cleanBase+string(filepath.Separator)); ok {
		suffix = trimmed
	} else if trimmed, ok := strings.CutPrefix(filepath.ToSlash(target), filepath.ToSlash(cleanBase)+"/"); ok {
		suffix = trimmed
	}
	for part := range strings.FieldsFuncSeq(suffix, func(r rune) bool { return r == '/' || r == rune(filepath.Separator) }) {
		if part == ".." {
			return nil, "", errors.New("generated file path contains a parent component")
		}
	}
	absBase, err := filepath.Abs(base)
	if err != nil {
		return nil, "", err
	}
	absTarget, err := filepath.Abs(target)
	if err != nil {
		return nil, "", err
	}
	path, err := filepath.Rel(absBase, absTarget)
	if err != nil || path == "." || !filepath.IsLocal(path) {
		return nil, "", errors.New("generated file path must be below the output root")
	}
	root, err := os.OpenRoot(absBase)
	return root, path, err
}

// Validate each component without following a link. Root keeps all subsequent
// I/O confined even if a component is replaced concurrently.
func outputPath(root *os.Root, path string, create bool) error {
	parent := "."
	parts := strings.Split(path, string(filepath.Separator))
	for i, part := range parts {
		parent = filepath.Join(parent, part)
		entry, err := root.Lstat(parent)
		if errors.Is(err, fs.ErrNotExist) && i < len(parts)-1 && create {
			if err := root.Mkdir(parent, 0o755); err != nil && !errors.Is(err, fs.ErrExist) {
				return err
			}
			entry, err = root.Lstat(parent)
		}
		if errors.Is(err, fs.ErrNotExist) && create && i == len(parts)-1 {
			return nil
		}
		if err != nil {
			return err
		}
		if entry.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("%w: %q", ErrSymlink, parent)
		}
	}
	return nil
}

func atomicWrite(root *os.Root, path, body string) error {
	if err := outputPath(root, path, true); err != nil {
		return err
	}
	dir, err := root.OpenRoot(filepath.Dir(path))
	if err != nil {
		return err
	}
	defer dir.Close()
	name := filepath.Base(path)
	temp := ".matice-" + rand.Text() + ".tmp"
	file, err := dir.OpenFile(temp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	defer func() { _ = dir.Remove(temp) }()
	_, writeErr := file.WriteString(body)
	// Close before rename, including when a write or sync failed.
	if err := errors.Join(writeErr, file.Sync(), file.Close()); err != nil {
		return err
	}
	return dir.Rename(temp, name)
}

func (m Matice) cached(nonce string) (string, bool, error) {
	root, path, err := m.output()
	if err != nil {
		return "", false, fmt.Errorf("%w: %w", ErrRead, err)
	}
	defer root.Close()
	if err := outputPath(root, path, false); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return "", false, nil
		}
		return "", false, fmt.Errorf("%w: %w", ErrRead, err)
	}
	data, err := readRegular(root, path, maxCache)
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, ErrInputTooLarge) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	fallback, tree, export, err := parseCache(data)
	if err != nil {
		return "", false, nil
	}
	body := header + object(m.locale, fallback, tree, false) + "\n"
	if export {
		body += "\n"
	}
	return wrapHTML(body, nonce, true), true, nil
}

func (m Matice) ensureFile() {
	root, path, err := m.output()
	if err != nil {
		return
	}
	err = outputPath(root, path, false)
	_ = root.Close()
	if errors.Is(err, fs.ErrNotExist) {
		// If generation fails, the render retries via the normal inline path.
		_, _ = m.GenerateFile(true)
	}
}

// RunGenerate writes the file and reports its path, like PHP's Artisan
// matice:generate. For example, m.RunGenerate(os.Stdout, true) omits export.
func (m Matice) RunGenerate(out io.Writer, noExport bool) error {
	path, err := m.GenerateFile(!noExport)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, "Matice translations file generated at "+path)
	return err
}
