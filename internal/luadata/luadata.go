// Package luadata reads and writes Lua data files: a `return { … }` of
// literal tables, strings, numbers and booleans. Key order is kept and
// numbers keep their spelling (0xee031111 stays hex), so read → write is
// stable and diffs stay small. Comments are not kept.
package luadata

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// Kind of a value.
type Kind int

const (
	Nil Kind = iota
	Bool
	Number
	String
	Table
)

// Value is a Lua literal.
type Value struct {
	Kind Kind
	B    bool
	N    string // number as written
	S    string
	T    *Tab
}

// Field is a table entry; Key is "" for positional (list) entries.
type Field struct {
	Key string
	Val *Value
}

// Tab is an ordered Lua table.
type Tab struct{ Fields []Field }

// Constructors.
func Str(s string) *Value   { return &Value{Kind: String, S: s} }
func Boolean(b bool) *Value { return &Value{Kind: Bool, B: b} }
func Num(n string) *Value   { return &Value{Kind: Number, N: n} }
func Int(n int) *Value      { return &Value{Kind: Number, N: strconv.Itoa(n)} }
func NewTab() *Value        { return &Value{Kind: Table, T: &Tab{}} }

// Get returns the value at key (nil when absent).
func (t *Tab) Get(key string) *Value {
	if t == nil {
		return nil
	}
	for _, f := range t.Fields {
		if f.Key == key {
			return f.Val
		}
	}
	return nil
}

// Set replaces key's value or appends it.
func (t *Tab) Set(key string, v *Value) {
	for i, f := range t.Fields {
		if f.Key == key {
			t.Fields[i].Val = v
			return
		}
	}
	t.Fields = append(t.Fields, Field{key, v})
}

// Delete removes key; it reports whether it was present.
func (t *Tab) Delete(key string) bool {
	for i, f := range t.Fields {
		if f.Key == key {
			t.Fields = append(t.Fields[:i], t.Fields[i+1:]...)
			return true
		}
	}
	return false
}

// List returns the positional entries.
func (t *Tab) List() []*Value {
	if t == nil {
		return nil
	}
	var out []*Value
	for _, f := range t.Fields {
		if f.Key == "" {
			out = append(out, f.Val)
		}
	}
	return out
}

// Append adds a positional entry.
func (t *Tab) Append(v *Value) { t.Fields = append(t.Fields, Field{"", v}) }

// Keys lists named keys in order.
func (t *Tab) Keys() []string {
	var out []string
	for _, f := range t.Fields {
		if f.Key != "" {
			out = append(out, f.Key)
		}
	}
	return out
}

// IsList reports whether every entry is positional.
func (t *Tab) IsList() bool {
	for _, f := range t.Fields {
		if f.Key != "" {
			return false
		}
	}
	return true
}

// Clone deep-copies a value.
func (v *Value) Clone() *Value {
	if v == nil {
		return nil
	}
	c := *v
	if v.T != nil {
		c.T = &Tab{Fields: make([]Field, len(v.T.Fields))}
		for i, f := range v.T.Fields {
			c.T.Fields[i] = Field{f.Key, f.Val.Clone()}
		}
	}
	return &c
}

// Text returns a scalar as plain text (strings unquoted).
func (v *Value) Text() string {
	if v == nil {
		return ""
	}
	switch v.Kind {
	case String:
		return v.S
	case Number:
		return v.N
	case Bool:
		return strconv.FormatBool(v.B)
	case Table:
		return Inline(v)
	}
	return "nil"
}

// Truthy is false for nil and false.
func (v *Value) Truthy() bool {
	return v != nil && v.Kind != Nil && !(v.Kind == Bool && !v.B)
}

// Equal compares two values structurally.
func Equal(a, b *Value) bool { return Inline(a) == Inline(b) }

// ── writer ───────────────────────────────────────────────────────────────

const maxInline = 120

// IsIdent reports whether s can be written as a bare key.
func IsIdent(s string) bool {
	if s == "" || keywords[s] {
		return false
	}
	for i, c := range s {
		if !(c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || i > 0 && c >= '0' && c <= '9') {
			return false
		}
	}
	return true
}

var keywords = map[string]bool{"and": true, "break": true, "do": true, "else": true, "elseif": true, "end": true,
	"false": true, "for": true, "function": true, "goto": true, "if": true, "in": true, "local": true, "nil": true,
	"not": true, "or": true, "repeat": true, "return": true, "then": true, "true": true, "until": true, "while": true}

// Quote writes a Lua string literal.
func Quote(s string) string {
	q := byte('"')
	if strings.Contains(s, `"`) && !strings.Contains(s, "'") {
		q = '\''
	}
	var b strings.Builder
	b.WriteByte(q)
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == q || c == '\\':
			b.WriteByte('\\')
			b.WriteByte(c)
		case c == '\n':
			b.WriteString(`\n`)
		case c == '\t':
			b.WriteString(`\t`)
		case c == '\r':
			b.WriteString(`\r`)
		case c < 32 || c == 127:
			fmt.Fprintf(&b, `\%03d`, c)
		default:
			b.WriteByte(c)
		}
	}
	b.WriteByte(q)
	return b.String()
}

func keyText(k string) string {
	if IsIdent(k) {
		return k
	}
	return "[" + Quote(k) + "]"
}

// Inline renders a value on one line.
func Inline(v *Value) string {
	if v == nil {
		return "nil"
	}
	switch v.Kind {
	case Bool:
		return strconv.FormatBool(v.B)
	case Number:
		return v.N
	case String:
		return Quote(v.S)
	case Table:
		if len(v.T.Fields) == 0 {
			return "{}"
		}
		parts := make([]string, len(v.T.Fields))
		for i, f := range v.T.Fields {
			if f.Key == "" {
				parts[i] = Inline(f.Val)
			} else {
				parts[i] = keyText(f.Key) + " = " + Inline(f.Val)
			}
		}
		return "{ " + strings.Join(parts, ", ") + " }"
	}
	return "nil"
}

// pretty writes v; indent is the block's indentation, col the column the
// value starts at (decides whether it fits on one line).
func pretty(b *strings.Builder, v *Value, indent, col int, force bool) {
	if v.Kind != Table || len(v.T.Fields) == 0 {
		b.WriteString(Inline(v))
		return
	}
	if !force {
		if in := Inline(v); col+len(in) <= maxInline {
			b.WriteString(in)
			return
		}
	}
	pad := strings.Repeat(" ", indent+4)
	kw := 0
	for _, f := range v.T.Fields {
		if f.Key != "" && len(keyText(f.Key)) > kw {
			kw = len(keyText(f.Key))
		}
	}
	b.WriteString("{\n")
	for _, f := range v.T.Fields {
		b.WriteString(pad)
		if f.Key != "" {
			k := keyText(f.Key)
			b.WriteString(k + strings.Repeat(" ", kw-len(k)) + " = ")
			pretty(b, f.Val, indent+4, indent+4+kw+3, false)
		} else {
			pretty(b, f.Val, indent+4, indent+4, false)
		}
		b.WriteString(",\n")
	}
	b.WriteString(strings.Repeat(" ", indent) + "}")
}

// Format renders a data file: header comment lines, then `return <v>`.
func Format(header string, v *Value) string {
	var b strings.Builder
	if header != "" {
		for _, l := range strings.Split(strings.TrimRight(header, "\n"), "\n") {
			if l == "" {
				b.WriteString("--\n")
			} else {
				b.WriteString("-- " + l + "\n")
			}
		}
		b.WriteString("\n")
	}
	b.WriteString("return ")
	pretty(&b, v, 0, 7, true)
	b.WriteString("\n")
	return b.String()
}

// SortedKeys returns the named keys of t sorted.
func SortedKeys(t *Tab) []string {
	k := t.Keys()
	sort.Strings(k)
	return k
}
