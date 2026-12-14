package matice

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"go.yaml.in/yaml/v3"
)

// An array preserves PHP's key order and replaces duplicate keys in place.
// A canonical decimal key in int64 range is an integer key.
type array struct {
	keys   []string
	values map[string]any
}

func newArray() *array { return &array{values: make(map[string]any)} }

func (a *array) set(key string, value any) {
	if _, exists := a.values[key]; !exists {
		a.keys = append(a.keys, key)
	}
	a.values[key] = value
}

func (a *array) clone() *array {
	return &array{keys: slices.Clone(a.keys), values: maps.Clone(a.values)}
}

func integerKey(key string) bool {
	number, err := strconv.ParseInt(key, 10, 64)
	return err == nil && strconv.FormatInt(number, 10) == key
}

func merge(first, second *array) *array {
	out := newArray()
	next := 0
	for _, list := range []*array{first, second} {
		for _, key := range list.keys {
			target := key
			if integerKey(key) {
				target = strconv.Itoa(next)
				next++
			}
			out.set(target, list.values[key])
		}
	}
	return out
}

func parseJSON(data []byte, depth int) (*array, error) {
	return parseJSONWithNegativeZero(data, depth, false)
}

func parseJSONWithNegativeZero(data []byte, depth int, preserve bool) (*array, error) {
	if !utf8.Valid(data) || !validSurrogates(data) {
		return nil, ErrInvalidCatalog
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber()
	value, err := jsonValue(d, depth, preserve)
	if err != nil {
		return nil, err
	}
	result, ok := value.(*array)
	if _, err := d.Token(); !ok || err != io.EOF {
		return nil, ErrInvalidCatalog
	}
	return result, nil
}

// encoding/json replaces unpaired UTF-16 escapes. PHP rejects the file.
func validSurrogates(data []byte) bool {
	for i := 0; i+1 < len(data); i++ {
		if data[i] != '\\' {
			continue
		}
		i++
		if data[i] != 'u' || i+4 >= len(data) {
			continue
		}
		unit, _ := strconv.ParseUint(string(data[i+1:i+5]), 16, 16)
		i += 4
		switch {
		case unit >= 0xD800 && unit <= 0xDBFF:
			if i+6 >= len(data) || data[i+1] != '\\' || data[i+2] != 'u' {
				return false
			}
			low, err := strconv.ParseUint(string(data[i+3:i+7]), 16, 16)
			if err != nil || low < 0xDC00 || low > 0xDFFF {
				return false
			}
			i += 6
		case unit >= 0xDC00 && unit <= 0xDFFF:
			return false
		}
	}
	return true
}

func jsonValue(d *json.Decoder, depth int, preserve bool) (any, error) {
	token, err := d.Token()
	if err != nil {
		return nil, ErrInvalidCatalog
	}
	switch value := token.(type) {
	case json.Number:
		if i, err := value.Int64(); err == nil && !(preserve && value == "-0") {
			return i, nil
		}
		f, err := value.Float64()
		if err != nil {
			return nil, ErrInvalidCatalog
		}
		return f, nil
	case json.Delim:
		if depth <= 0 {
			return nil, ErrInvalidCatalog
		}
		result := newArray()
		for i := 0; d.More(); i++ {
			key := strconv.Itoa(i)
			if value == '{' {
				token, err := d.Token()
				var ok bool
				key, ok = token.(string)
				if err != nil || !ok {
					return nil, ErrInvalidCatalog
				}
			}
			if key == "__proto__" {
				return nil, ErrReservedKey
			}
			child, err := jsonValue(d, depth-1, preserve)
			if err != nil {
				return nil, err
			}
			result.set(key, child)
		}
		if _, err := d.Token(); err != nil {
			return nil, ErrInvalidCatalog
		}
		return result, nil
	default:
		return value, nil
	}
}

func parseYAML(data []byte) (*array, error) {
	d := yaml.NewDecoder(bytes.NewReader(data))
	var doc yaml.Node
	if err := d.Decode(&doc); err != nil || len(doc.Content) != 1 {
		return nil, ErrInvalidCatalog
	}
	if err := d.Decode(new(yaml.Node)); err != io.EOF {
		return nil, ErrInvalidCatalog
	}
	value, err := yamlValue(doc.Content[0], maxJSONDepth)
	if err != nil {
		return nil, err
	}
	if result, ok := value.(*array); ok {
		return result, nil
	}
	return nil, ErrInvalidCatalog
}

func yamlValue(node *yaml.Node, depth int) (any, error) {
	if node.Kind == yaml.ScalarNode {
		if node.ShortTag() == "!!null" {
			return nil, nil
		}
		if node.ShortTag() == "!!str" {
			return node.Value, nil
		}
		switch node.ShortTag() {
		case "!!bool", "!!int", "!!float":
			var value any
			if err := node.Decode(&value); err == nil {
				if data, err := json.Marshal(value); err == nil {
					d := json.NewDecoder(bytes.NewReader(data))
					d.UseNumber()
					return jsonValue(d, depth, node.ShortTag() == "!!float")
				}
			}
		}
		return nil, ErrInvalidCatalog
	}
	if depth <= 0 ||
		(node.Kind != yaml.MappingNode && node.Kind != yaml.SequenceNode) ||
		(node.Kind == yaml.MappingNode && node.ShortTag() != "!!map") ||
		(node.Kind == yaml.SequenceNode && node.ShortTag() != "!!seq") {
		return nil, ErrInvalidCatalog
	}
	result := newArray()
	for i := 0; i < len(node.Content); i++ {
		key := strconv.Itoa(i)
		if node.Kind == yaml.MappingNode {
			name := node.Content[i]
			if name.Kind != yaml.ScalarNode || (name.ShortTag() != "!!str" && name.ShortTag() != "!!int") {
				return nil, ErrInvalidCatalog
			}
			key = name.Value
			i++
		}
		if key == "__proto__" {
			return nil, ErrReservedKey
		}
		if _, exists := result.values[key]; exists {
			return nil, ErrInvalidCatalog
		}
		child, err := yamlValue(node.Content[i], depth-1)
		if err != nil {
			return nil, err
		}
		result.set(key, child)
	}
	return result, nil
}

func (a *array) json() string {
	var out strings.Builder
	writeJSON(&out, a)
	return out.String()
}

func writeJSON(out *strings.Builder, value any) {
	switch value := value.(type) {
	case *array:
		list := true
		for i, key := range value.keys {
			if key != strconv.Itoa(i) {
				list = false
				break
			}
		}
		if list {
			out.WriteByte('[')
		} else {
			out.WriteByte('{')
		}
		for i, key := range value.keys {
			if i > 0 {
				out.WriteByte(',')
			}
			if !list {
				writeJSONString(out, key)
				out.WriteByte(':')
			}
			writeJSON(out, value.values[key])
		}
		if list {
			out.WriteByte(']')
		} else {
			out.WriteByte('}')
		}
	case string:
		writeJSONString(out, value)
	case bool:
		out.WriteString(strconv.FormatBool(value))
	case int64:
		out.WriteString(strconv.FormatInt(value, 10))
	case float64:
		out.WriteString(phpFloat(value))
	case nil:
		out.WriteString("null")
	default:
		panic(fmt.Sprintf("unexpected catalogue value of type %T", value))
	}
}

func phpFloat(value float64) string {
	if value == 0 || (value >= 1e-4 && value < 1e17) || (value <= -1e-4 && value > -1e17) {
		return strconv.FormatFloat(value, 'f', -1, 64)
	}
	mantissa, exponent, _ := strings.Cut(strconv.FormatFloat(value, 'e', -1, 64), "e")
	if !strings.Contains(mantissa, ".") {
		mantissa += ".0"
	}
	return mantissa + "e" + exponent[:1] + strings.TrimLeft(exponent[1:], "0")
}
