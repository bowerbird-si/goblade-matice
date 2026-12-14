package matice

import (
	"fmt"
	"strings"
)

// Restrictions represents PHP's per-call only and except options. A nil
// slice inherits the config, while []string{} clears that filter.
type Restrictions struct {
	// Only limits exported translations to the named locales or namespaces.
	Only []string
	// Except removes the named locales or namespaces from exported translations.
	Except []string
	other  bool
}

func (r Restrictions) empty() bool { return r.Only == nil && r.Except == nil && !r.other }

func restrict(tree *array, locales, only, except []string) (*array, error) {
	if names := resolve(tree, locales, only); len(names) != 0 {
		original := tree
		tree = newArray()
		for _, name := range names {
			if value, exact := original.values[name]; exact && !strings.Contains(name, "/") {
				if err := checkKey(name); err != nil {
					return nil, err
				}
				tree.set(name, value)
				continue
			}
			direct, path := address(name)
			if len(path) > maxFolderDepth {
				return nil, fmt.Errorf("%w: %q", ErrDepth, name)
			}
			for _, key := range path {
				if err := checkKey(key); err != nil {
					return nil, err
				}
			}
			value, exact := original.values[direct]
			if direct == "" || !exact {
				value = walk(original, path)
			}
			setPath(tree, path, value)
		}
	}
	for _, name := range resolve(tree, locales, except) {
		if _, exact := tree.values[name]; exact && !strings.Contains(name, "/") {
			forgetPath(tree, []string{name})
			continue
		}
		direct, path := address(name)
		if _, exact := tree.values[direct]; direct != "" && exact {
			path = []string{direct}
		}
		forgetPath(tree, path)
	}
	return tree, nil
}

func resolve(tree *array, locales, names []string) []string {
	var resolved []string
	if len(locales) == 0 {
		locales = tree.keys
	}
	for _, name := range names {
		name = strings.ReplaceAll(strings.Trim(name, "/\\"), "\\", "/")
		if tree.values[name] != nil {
			resolved = append(resolved, name)
			continue
		}
		if locale, path, qualified := strings.Cut(name, "/"); qualified && tree.values[locale] != nil {
			resolved = append(resolved, locale+"/"+withoutSuffix(path))
			continue
		}
		name = withoutSuffix(name)
		if name == "" {
			continue
		}
		first, _, _ := strings.Cut(name, "/")
		if tree.values[first] != nil {
			resolved = append(resolved, name)
			continue
		}
		for _, locale := range locales {
			if tree.values[locale] != nil {
				resolved = append(resolved, locale+"/"+name)
			}
		}
	}
	return resolved
}

func withoutSuffix(path string) string {
	if i := strings.LastIndexByte(path, '.'); i >= 0 {
		return path[:i]
	}
	return path
}

func address(name string) (direct string, path []string) {
	locale, nested, qualified := strings.Cut(name, "/")
	if qualified {
		nested = strings.ReplaceAll(withoutSuffix(nested), "/", ".")
		return "", append([]string{locale}, strings.Split(nested, ".")...)
	}
	direct = withoutSuffix(name)
	return direct, strings.Split(direct, ".")
}

func walk(tree *array, path []string) any {
	var value any = tree
	for _, key := range path {
		node, ok := value.(*array)
		if !ok {
			return nil
		}
		value = node.values[key]
	}
	return value
}

func setPath(tree *array, path []string, value any) {
	for _, key := range path[:len(path)-1] {
		node, ok := tree.values[key].(*array)
		if ok {
			node = node.clone()
		} else {
			node = newArray()
		}
		tree.set(key, node)
		tree = node
	}
	tree.set(path[len(path)-1], value)
}

func forgetPath(tree *array, path []string) {
	value := walk(tree, path[:len(path)-1])
	parent, ok := value.(*array)
	if !ok {
		return
	}
	key := path[len(path)-1]
	if _, exists := parent.values[key]; !exists {
		return
	}
	parent = parent.clone()
	delete(parent.values, key)
	for i, entry := range parent.keys {
		if entry == key {
			parent.keys = append(parent.keys[:i], parent.keys[i+1:]...)
			break
		}
	}
	if len(path) == 1 {
		*tree = *parent
	} else {
		setPath(tree, path[:len(path)-1], parent)
	}
}
