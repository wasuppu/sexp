package sexp

import (
	"fmt"
	"strconv"
	"strings"
)

var eof = byte(0)

type Sexp interface{ s() }
type Atom interface {
	a()
	s()
}

type List []Sexp

func (v List) s() {}

func (v List) String() string {
	builder := strings.Builder{}
	builder.WriteString("(")
	for i := range v {
		if i > 0 {
			builder.WriteString(" ")
		}
		builder.WriteString(fmt.Sprintf("%s", v[i]))
	}
	builder.WriteString(")")
	return builder.String()
}

type String string

func (v String) s() {}
func (v String) a() {}

func (v String) String() string {
	return string(v)
}

type Symbol string

func (v Symbol) s() {}
func (v Symbol) a() {}

func (v Symbol) String() string {
	return string(v)
}

type Int int

func (v Int) s() {}
func (v Int) a() {}

func (v Int) String() string {
	return fmt.Sprint(int(v))
}

type Float float64

func (v Float) s() {}
func (v Float) a() {}

func (v Float) String() string {
	return fmt.Sprint(float64(v))
}

type Parser struct {
	inp string
	pos int
}

func Parse(inp string) Sexp {
	p := Parser{inp: inp}
	sexp := p.parseSexp()
	if p.pos != len(p.inp) {
		fmt.Println("not to the end")
	}
	return sexp
}

func (p *Parser) parseSexp() Sexp {
	var sexp Sexp

	p.consumeSpaces()
	c := p.peek()
	if c == '(' {
		sexp = p.parseList()
	} else if c != eof {
		sexp = p.parseAtom()
	}
	p.consumeSpaces()
	return sexp
}

func (p *Parser) parseList() List {
	var sexp List
	p.expect('(')
	for !p.isAtEnd() {
		p.consumeSpaces()
		c := p.peek()
		if c == ')' || c == eof {
			break
		}
		sexp = append(sexp, p.parseSexp())
	}
	p.expect(')')
	return sexp
}

func (p *Parser) parseAtom() Atom {
	c := p.peek()
	if c == '"' {
		return p.parseQuotedAtom()
	} else {
		return p.parseUnquotedAtom()
	}
}

func atomOfString(s string) Atom {
	n, err := strconv.Atoi(s)
	if err == nil {
		return Int(n)
	}

	f, err := strconv.ParseFloat(s, 64)
	if err == nil {
		return Float(f)
	}

	return Symbol(s)
}

func (p *Parser) parseUnquotedAtom() Atom {
	atom := ""
	for !p.isAtEnd() {
		c := p.peek()
		if c == ';' {
			p.consumeLine()
			break
		}
		if c == ')' || isSpace(c) {
			break
		}
		atom += string(c)
		p.advance()
	}

	return atomOfString(atom)
}

func (p *Parser) parseQuotedAtom() String {
	atom := ""
	p.expect('"')
	for !p.isAtEnd() {
		c := p.peek()
		if c == '"' {
			break
		} else {
			atom += string(c)
			p.advance()
		}
	}
	p.expect('"')
	return String(atom)
}

func (p *Parser) consumeSpaces() {
	for {
		if p.isAtEnd() {
			return
		}

		c := p.peek()

		if isSpace(c) {
			p.advance()
		} else if c == ';' {
			p.consumeLine()
		} else {
			return
		}
	}
}

func (p *Parser) consumeLine() {
	for p.peek() != '\n' && !p.isAtEnd() {
		p.advance()
	}
}

func (p *Parser) expect(expected byte) bool {
	if p.isAtEnd() {
		return false
	}
	if p.inp[p.pos] != expected {
		return false
	}

	p.pos++
	return true
}

func (p Parser) isAtEnd() bool {
	return p.pos >= len(p.inp)
}

func (p Parser) peek() byte {
	if p.isAtEnd() {
		return eof
	}
	return p.inp[p.pos]
}

func (p *Parser) advance() byte {
	p.pos++
	return p.inp[p.pos-1]
}

func isSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r'
}
