package luadata

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

type parser struct {
	src  string
	pos  int
	line int
}

// ParseFile parses `return <literal>` (comments allowed).
func ParseFile(src string) (*Value, error) {
	p := &parser{src: src, line: 1}
	p.skip()
	if !p.word("return") {
		return nil, p.errf("expected 'return { … }' (data files hold one literal table)")
	}
	v, err := p.value()
	if err != nil {
		return nil, err
	}
	p.skip()
	if p.pos < len(p.src) && p.src[p.pos] == ';' {
		p.pos++
		p.skip()
	}
	if p.pos < len(p.src) {
		return nil, p.errf("unexpected %q after the returned value", p.peekText())
	}
	return v, nil
}

// ParseValue parses a single literal expression (used for user input).
func ParseValue(src string) (*Value, error) {
	p := &parser{src: src, line: 1}
	v, err := p.value()
	if err != nil {
		return nil, err
	}
	p.skip()
	if p.pos < len(p.src) {
		return nil, p.errf("unexpected %q", p.peekText())
	}
	return v, nil
}

func (p *parser) errf(f string, a ...any) error {
	return fmt.Errorf("line %d: %s", p.line, fmt.Sprintf(f, a...))
}

func (p *parser) peekText() string {
	end := min(p.pos+12, len(p.src))
	return p.src[p.pos:end]
}

// skip whitespace and comments.
func (p *parser) skip() {
	for p.pos < len(p.src) {
		c := p.src[p.pos]
		switch {
		case c == '\n':
			p.line++
			p.pos++
		case c == ' ' || c == '\t' || c == '\r':
			p.pos++
		case strings.HasPrefix(p.src[p.pos:], "--"):
			p.pos += 2
			if lvl, ok := p.longOpen(); ok {
				p.longBody(lvl)
				continue
			}
			for p.pos < len(p.src) && p.src[p.pos] != '\n' {
				p.pos++
			}
		default:
			return
		}
	}
}

// longOpen matches [[ or [==[ at pos; returns the level.
func (p *parser) longOpen() (int, bool) {
	if p.pos >= len(p.src) || p.src[p.pos] != '[' {
		return 0, false
	}
	i := p.pos + 1
	for i < len(p.src) && p.src[i] == '=' {
		i++
	}
	if i < len(p.src) && p.src[i] == '[' {
		lvl := i - p.pos - 1
		p.pos = i + 1
		return lvl, true
	}
	return 0, false
}

func (p *parser) longBody(lvl int) (string, error) {
	closer := "]" + strings.Repeat("=", lvl) + "]"
	end := strings.Index(p.src[p.pos:], closer)
	if end < 0 {
		return "", p.errf("unterminated long string")
	}
	s := p.src[p.pos : p.pos+end]
	p.line += strings.Count(s, "\n")
	p.pos += end + len(closer)
	if strings.HasPrefix(s, "\r\n") {
		s = s[2:]
	} else if strings.HasPrefix(s, "\n") {
		s = s[1:]
	}
	return s, nil
}

func (p *parser) word(w string) bool {
	if strings.HasPrefix(p.src[p.pos:], w) {
		end := p.pos + len(w)
		if end == len(p.src) || !isIdentChar(p.src[end]) {
			p.pos = end
			return true
		}
	}
	return false
}

func isIdentChar(c byte) bool {
	return c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
}

func (p *parser) value() (*Value, error) {
	p.skip()
	if p.pos >= len(p.src) {
		return nil, p.errf("unexpected end of input")
	}
	c := p.src[p.pos]
	switch {
	case c == '{':
		return p.table()
	case c == '"' || c == '\'':
		s, err := p.shortString()
		return Str(s), err
	case c == '[':
		if lvl, ok := p.longOpen(); ok {
			s, err := p.longBody(lvl)
			return Str(s), err
		}
	case c == '-' || c == '.' || c >= '0' && c <= '9':
		return p.number()
	case p.word("true"):
		return Boolean(true), nil
	case p.word("false"):
		return Boolean(false), nil
	case p.word("nil"):
		return &Value{Kind: Nil}, nil
	}
	return nil, p.errf("expected a literal (string, number, boolean or table), got %q — expressions and functions belong in user.lua", p.peekText())
}

func (p *parser) number() (*Value, error) {
	start := p.pos
	if p.src[p.pos] == '-' {
		p.pos++
		p.skip()
	}
	numStart := p.pos
	if strings.HasPrefix(p.src[p.pos:], "0x") || strings.HasPrefix(p.src[p.pos:], "0X") {
		p.pos += 2
		for p.pos < len(p.src) && strings.IndexByte("0123456789abcdefABCDEF.pP+-", p.src[p.pos]) >= 0 {
			if (p.src[p.pos] == '+' || p.src[p.pos] == '-') && !strings.ContainsAny(p.src[p.pos-1:p.pos], "pP") {
				break
			}
			p.pos++
		}
	} else {
		for p.pos < len(p.src) && strings.IndexByte("0123456789.eE+-", p.src[p.pos]) >= 0 {
			if (p.src[p.pos] == '+' || p.src[p.pos] == '-') && !strings.ContainsAny(p.src[p.pos-1:p.pos], "eE") {
				break
			}
			p.pos++
		}
	}
	text := p.src[numStart:p.pos]
	if text == "" {
		return nil, p.errf("bad number")
	}
	if _, err := strconv.ParseFloat(text, 64); err != nil {
		if _, err := strconv.ParseUint(strings.TrimPrefix(strings.ToLower(text), "0x"), 16, 64); err != nil || !strings.HasPrefix(strings.ToLower(text), "0x") {
			return nil, p.errf("bad number %q", text)
		}
	}
	if p.src[start] == '-' {
		text = "-" + text
	}
	return Num(text), nil
}

func (p *parser) shortString() (string, error) {
	q := p.src[p.pos]
	p.pos++
	var b strings.Builder
	for p.pos < len(p.src) {
		c := p.src[p.pos]
		switch {
		case c == q:
			p.pos++
			return b.String(), nil
		case c == '\n':
			return "", p.errf("unfinished string")
		case c == '\\':
			p.pos++
			if p.pos >= len(p.src) {
				return "", p.errf("unfinished string")
			}
			e := p.src[p.pos]
			p.pos++
			switch e {
			case 'n':
				b.WriteByte('\n')
			case 't':
				b.WriteByte('\t')
			case 'r':
				b.WriteByte('\r')
			case 'a':
				b.WriteByte('\a')
			case 'b':
				b.WriteByte('\b')
			case 'f':
				b.WriteByte('\f')
			case 'v':
				b.WriteByte('\v')
			case '\\', '"', '\'':
				b.WriteByte(e)
			case '\n':
				p.line++
				b.WriteByte('\n')
			case 'z':
				for p.pos < len(p.src) && strings.IndexByte(" \t\r\n", p.src[p.pos]) >= 0 {
					if p.src[p.pos] == '\n' {
						p.line++
					}
					p.pos++
				}
			case 'x':
				if p.pos+2 > len(p.src) {
					return "", p.errf("bad \\x escape")
				}
				n, err := strconv.ParseUint(p.src[p.pos:p.pos+2], 16, 8)
				if err != nil {
					return "", p.errf("bad \\x escape")
				}
				b.WriteByte(byte(n))
				p.pos += 2
			case 'u':
				end := strings.IndexByte(p.src[p.pos:], '}')
				if p.src[p.pos] != '{' || end < 0 {
					return "", p.errf("bad \\u escape")
				}
				n, err := strconv.ParseUint(p.src[p.pos+1:p.pos+end], 16, 32)
				if err != nil {
					return "", p.errf("bad \\u escape")
				}
				b.WriteString(string(rune(n)))
				p.pos += end + 1
			default:
				if e >= '0' && e <= '9' {
					j := p.pos - 1
					k := j
					for k < len(p.src) && k < j+3 && p.src[k] >= '0' && p.src[k] <= '9' {
						k++
					}
					n, _ := strconv.Atoi(p.src[j:k])
					if n > 255 {
						return "", p.errf("decimal escape too large")
					}
					b.WriteByte(byte(n))
					p.pos = k
				} else {
					return "", p.errf("invalid escape \\%c", e)
				}
			}
		default:
			_, size := utf8.DecodeRuneInString(p.src[p.pos:])
			b.WriteString(p.src[p.pos : p.pos+size])
			p.pos += size
		}
	}
	return "", p.errf("unfinished string")
}

func (p *parser) table() (*Value, error) {
	p.pos++ // {
	t := &Tab{}
	for {
		p.skip()
		if p.pos >= len(p.src) {
			return nil, p.errf("unclosed table")
		}
		if p.src[p.pos] == '}' {
			p.pos++
			return &Value{Kind: Table, T: t}, nil
		}
		key := ""
		switch {
		case p.src[p.pos] == '[' && !strings.HasPrefix(p.src[p.pos:], "[[") && !strings.HasPrefix(p.src[p.pos:], "[="):
			p.pos++
			k, err := p.value()
			if err != nil {
				return nil, err
			}
			p.skip()
			if p.pos >= len(p.src) || p.src[p.pos] != ']' {
				return nil, p.errf("expected ']'")
			}
			p.pos++
			key = k.Text()
			if k.Kind == Number {
				return nil, p.errf("numeric keys [%s] are not supported in data files", key)
			}
			if err := p.expect('='); err != nil {
				return nil, err
			}
		case isIdentStart(p.src[p.pos]):
			save, saveLine := p.pos, p.line
			i := p.pos
			for i < len(p.src) && isIdentChar(p.src[i]) {
				i++
			}
			name := p.src[p.pos:i]
			p.pos = i
			p.skip()
			if p.pos < len(p.src) && p.src[p.pos] == '=' && !keywords[name] {
				p.pos++
				key = name
			} else {
				p.pos, p.line = save, saveLine
			}
		}
		v, err := p.value()
		if err != nil {
			return nil, err
		}
		if key != "" && t.Get(key) != nil {
			return nil, p.errf("duplicate key %q", key)
		}
		t.Fields = append(t.Fields, Field{key, v})
		p.skip()
		if p.pos < len(p.src) && (p.src[p.pos] == ',' || p.src[p.pos] == ';') {
			p.pos++
			continue
		}
		p.skip()
		if p.pos < len(p.src) && p.src[p.pos] == '}' {
			continue
		}
		return nil, p.errf("expected ',' or '}' in table, got %q", p.peekText())
	}
}

func isIdentStart(c byte) bool { return c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }

func (p *parser) expect(c byte) error {
	p.skip()
	if p.pos >= len(p.src) || p.src[p.pos] != c {
		return p.errf("expected '%c'", c)
	}
	p.pos++
	return nil
}
