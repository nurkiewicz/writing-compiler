package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// TokenKind says what a Token represents.
type TokenKind int

const (
	NumberToken TokenKind = iota
	OperatorToken
)

// Token is a lexical element with its source text and byte offset. Number
// holds the value of a NumberToken, Op the character of an OperatorToken.
type Token struct {
	Kind   TokenKind
	Text   string
	Pos    int
	Number int32
	Op     byte
}

var (
	// A number may carry an adjacent sign, which is only recognized where
	// a number is expected (see Tokenize).
	numberRegex   = regexp.MustCompile(`^[+-]?\d+`)
	operatorRegex = regexp.MustCompile(`^[+\-*/]`)
	spaceRegex    = regexp.MustCompile(`^\s+`)
)

// Tokenize splits input into number and operator tokens, skipping whitespace.
// It knows nothing about grammar, except that a sign directly attached to
// digits belongs to the number unless the previous token was a number
// (so "3 -4" is 3, -, 4 while "3 - -4" is 3, -, -4).
func Tokenize(input string) ([]Token, error) {
	var tokens []Token
	for pos := 0; pos < len(input); {
		rest := input[pos:]
		if m := spaceRegex.FindString(rest); m != "" {
			pos += len(m)
			continue
		}

		afterNumber := len(tokens) > 0 && tokens[len(tokens)-1].Kind == NumberToken
		token, ok, err := nextToken(rest, pos, afterNumber)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, fmt.Errorf("error: unexpected character %q at position %d", firstRune(rest), pos)
		}
		tokens = append(tokens, token)
		pos += len(token.Text)
	}
	return tokens, nil
}

func firstRune(s string) string {
	for _, r := range s {
		return string(r)
	}
	return strings.TrimSpace(s)
}

// nextToken matches one token at the start of rest. Operators take priority
// after a number, numbers (with optional sign) take priority otherwise.
func nextToken(rest string, pos int, afterNumber bool) (Token, bool, error) {
	if afterNumber {
		if tok, ok := matchOperator(rest, pos); ok {
			return tok, true, nil
		}
		return matchNumber(rest, pos)
	}
	if tok, ok, err := matchNumber(rest, pos); ok || err != nil {
		return tok, ok, err
	}
	tok, ok := matchOperator(rest, pos)
	return tok, ok, nil
}

func matchOperator(rest string, pos int) (Token, bool) {
	m := operatorRegex.FindString(rest)
	if m == "" {
		return Token{}, false
	}
	return Token{Kind: OperatorToken, Text: m, Pos: pos, Op: m[0]}, true
}

func matchNumber(rest string, pos int) (Token, bool, error) {
	m := numberRegex.FindString(rest)
	if m == "" {
		return Token{}, false, nil
	}
	n, err := strconv.ParseInt(m, 10, 32)
	if err != nil {
		return Token{}, false, fmt.Errorf("error: invalid 32-bit signed integer %q at position %d", m, pos)
	}
	return Token{Kind: NumberToken, Text: m, Pos: pos, Number: int32(n)}, true, nil
}
