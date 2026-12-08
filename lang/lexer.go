// Package lang implements the Buriyani programming language:
// a small, dynamically typed, garbage collected, high-level language
// with Sinhala-flavoured keywords.
package lang

import (
	"fmt"
	"strings"
)

// TokType is the kind of a lexical token.
type TokType int

const (
	EOF TokType = iota
	IDENT
	NUMBER
	STRING
	KEYWORD
	OP
)

// Token is one lexical unit of Buriyani source code.
type Token struct {
	Type TokType
	Lit  string
	Line int
}

// Keywords of the language.
var keywords = map[string]bool{
	"buriyani_start":  true, // program begins (open the pot)
	"buriyani_finish": true, // program ends (close the pot)
	"bath":            true, // declare a variable ("rice")
	"nam":             true, // if
	"nathnam":         true, // else
	"badagini_nam":    true, // while ("while hungry")
	"hama":            true, // for each ("every")
	"bada_piruna":     true, // break ("stomach full")
	"thawa_ekak":      true, // continue ("one more")
	"recipe":          true, // function
	"serve":           true, // return
	"ow":              true, // true
	"naha":            true, // false
	"his_pingana":     true, // null ("empty plate")
}

// BError is every error Buriyani can raise, with a kitchen-themed kind.
type BError struct {
	Kind string
	Msg  string
	Line int
}

func (e *BError) Error() string {
	if e.Line > 0 {
		return fmt.Sprintf("%s (line %d): %s", e.Kind, e.Line, e.Msg)
	}
	return e.Kind + ": " + e.Msg
}

func syntaxErr(line int, format string, a ...any) *BError {
	return &BError{Kind: "BathPichchilaError", Msg: fmt.Sprintf(format, a...), Line: line}
}

// Lex turns source code into tokens.
func Lex(src string) ([]Token, error) {
	var toks []Token
	r := []rune(src)
	line := 1
	i := 0
	for i < len(r) {
		c := r[i]
		switch {
		case c == '\n':
			line++
			i++
		case c == ' ' || c == '\t' || c == '\r':
			i++
		case c == '/' && i+1 < len(r) && r[i+1] == '/':
			for i < len(r) && r[i] != '\n' {
				i++
			}
		case isDigit(c):
			start := i
			dot := false
			for i < len(r) && (isDigit(r[i]) || (r[i] == '.' && !dot && i+1 < len(r) && isDigit(r[i+1]))) {
				if r[i] == '.' {
					dot = true
				}
				i++
			}
			toks = append(toks, Token{NUMBER, string(r[start:i]), line})
		case c == '"':
			i++
			var sb strings.Builder
			startLine := line
			for {
				if i >= len(r) {
					return nil, syntaxErr(startLine, "wachanaya (string) eka iwara karala naha. Closing \" eka amathaka wela.")
				}
				ch := r[i]
				if ch == '"' {
					i++
					break
				}
				if ch == '\n' {
					line++
				}
				if ch == '\\' && i+1 < len(r) {
					i++
					switch r[i] {
					case 'n':
						sb.WriteRune('\n')
					case 't':
						sb.WriteRune('\t')
					case '"':
						sb.WriteRune('"')
					case '\\':
						sb.WriteRune('\\')
					default:
						sb.WriteRune('\\')
						sb.WriteRune(r[i])
					}
					i++
					continue
				}
				sb.WriteRune(ch)
				i++
			}
			toks = append(toks, Token{STRING, sb.String(), line})
		case isLetter(c):
			start := i
			for i < len(r) && (isLetter(r[i]) || isDigit(r[i])) {
				i++
			}
			word := string(r[start:i])
			t := IDENT
			if keywords[word] {
				t = KEYWORD
			}
			toks = append(toks, Token{t, word, line})
		default:
			if i+1 < len(r) {
				two := string(r[i : i+2])
				switch two {
				case "==", "!=", "<=", ">=", "&&", "||":
					toks = append(toks, Token{OP, two, line})
					i += 2
					continue
				}
			}
			if strings.ContainsRune("+-*/%<>=!(){}[],;:", c) {
				toks = append(toks, Token{OP, string(c), line})
				i++
				continue
			}
			return nil, syntaxErr(line, "'%c' kiyana ingredient eka recipe ekata ayithi naha.", c)
		}
	}
	toks = append(toks, Token{EOF, "", line})
	return toks, nil
}

func isDigit(c rune) bool  { return c >= '0' && c <= '9' }
func isLetter(c rune) bool { return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') }
