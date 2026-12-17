// Package desk is the desktop layer of Hyperspace: one state file
// (theme, wallpapers, bar layout, notification settings, favorites) that is
// rendered into small include files of every component, plus the
// wallpaper, notification and rofi menu managers built on it.
package desk

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// KV is an ordered "key = value" file. Comments and blank lines survive a
// rewrite; Set replaces a key in place or appends it.
type KV struct {
	Path  string
	lines []kvLine
}

type kvLine struct {
	key, val string
	raw      string // comment / blank line when key == ""
}

// ReadKV loads a file; a missing file is an empty KV.
func ReadKV(path string) (*KV, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &KV{Path: path}, nil
		}
		return nil, err
	}
	return ParseKV(path, string(b)), nil
}

// ParseKV parses text. Lines without '=' are kept as comments.
func ParseKV(path, text string) *KV {
	k := &KV{Path: path}
	for _, line := range strings.Split(strings.TrimRight(text, "\n"), "\n") {
		t := strings.TrimSpace(line)
		key, val, ok := strings.Cut(t, "=")
		if t == "" || t[0] == '#' || t[0] == ';' || !ok {
			k.lines = append(k.lines, kvLine{raw: line})
			continue
		}
		k.lines = append(k.lines, kvLine{key: strings.TrimSpace(key), val: cleanValue(val)})
	}
	if len(k.lines) == 1 && k.lines[0].key == "" && k.lines[0].raw == "" {
		k.lines = nil
	}
	return k
}

// cleanValue trims, drops a trailing " # comment" and surrounding quotes.
// "#rrggbb" values survive because a comment needs whitespace before '#'.
func cleanValue(v string) string {
	v = strings.TrimSpace(v)
	if strings.HasPrefix(v, `"`) {
		if j := strings.Index(v[1:], `"`); j >= 0 {
			return v[1 : j+1]
		}
	}
	for i := 1; i < len(v); i++ {
		if v[i] == '#' && (v[i-1] == ' ' || v[i-1] == '\t') {
			return strings.TrimSpace(v[:i])
		}
	}
	return v
}

// Get returns a value and whether the key exists.
func (k *KV) Get(key string) (string, bool) {
	for i := len(k.lines) - 1; i >= 0; i-- {
		if k.lines[i].key == key {
			return k.lines[i].val, true
		}
	}
	return "", false
}

// Value returns the value or def.
func (k *KV) Value(key, def string) string {
	if v, ok := k.Get(key); ok && v != "" {
		return v
	}
	return def
}

// Bool reads yes/no/true/false/on/off/1/0.
func (k *KV) Bool(key string, def bool) bool {
	v, ok := k.Get(key)
	if !ok {
		return def
	}
	switch strings.ToLower(v) {
	case "yes", "true", "on", "1":
		return true
	case "no", "false", "off", "0":
		return false
	}
	return def
}

// Set replaces the key in place or appends it. It reports a change.
func (k *KV) Set(key, val string) bool {
	for i := range k.lines {
		if k.lines[i].key == key {
			if k.lines[i].val == val {
				return false
			}
			k.lines[i].val = val
			return true
		}
	}
	k.lines = append(k.lines, kvLine{key: key, val: val})
	return true
}

// Unset removes the key. It reports whether it existed.
func (k *KV) Unset(key string) bool {
	out := k.lines[:0]
	found := false
	for _, l := range k.lines {
		if l.key == key {
			found = true
			continue
		}
		out = append(out, l)
	}
	k.lines = out
	return found
}

// Keys in file order.
func (k *KV) Keys() []string {
	var out []string
	for _, l := range k.lines {
		if l.key != "" {
			out = append(out, l.key)
		}
	}
	return out
}

// Prefix lists keys that start with p, in file order.
func (k *KV) Prefix(p string) []string {
	var out []string
	for _, key := range k.Keys() {
		if strings.HasPrefix(key, p) {
			out = append(out, key)
		}
	}
	return out
}

// Map is a copy of all values.
func (k *KV) Map() map[string]string {
	m := map[string]string{}
	for _, l := range k.lines {
		if l.key != "" {
			m[l.key] = l.val
		}
	}
	return m
}

func formatValue(v string) string {
	if v != strings.TrimSpace(v) || strings.Contains(v, " #") || strings.Contains(v, "\t#") || strings.HasPrefix(v, `"`) {
		return `"` + v + `"`
	}
	return v
}

// String renders the file.
func (k *KV) String() string {
	var b strings.Builder
	for _, l := range k.lines {
		if l.key == "" {
			b.WriteString(l.raw)
		} else {
			fmt.Fprintf(&b, "%s = %s", l.key, formatValue(l.val))
		}
		b.WriteByte('\n')
	}
	return b.String()
}

// Save writes the file atomically.
func (k *KV) Save() error { return WriteFile(k.Path, k.String()) }

// WriteFile writes atomically, creating parent dirs.
func WriteFile(path, content string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".hs-tmp"
	if err := os.WriteFile(tmp, []byte(content), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// sortedKeys returns map keys sorted.
func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
