package main

import (
	"reflect"
	"testing"
)

func num(text string, pos int, value int32) Token {
	return Token{Kind: NumberToken, Text: text, Pos: pos, Number: value}
}

func op(c byte, pos int) Token {
	return Token{Kind: OperatorToken, Text: string(c), Pos: pos, Op: c}
}

func TestTokenize(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []Token
	}{
		{"empty", "", nil},
		{"only whitespace", " \t ", nil},
		{"single number", "42", []Token{num("42", 0, 42)}},
		{"surrounding whitespace", "  7  ", []Token{num("7", 2, 7)}},
		{"all operators", "1+2-3*4/5", []Token{
			num("1", 0, 1), op('+', 1), num("2", 2, 2), op('-', 3), num("3", 4, 3),
			op('*', 5), num("4", 6, 4), op('/', 7), num("5", 8, 5),
		}},
		{"spaces around operator", "3 + 4", []Token{num("3", 0, 3), op('+', 2), num("4", 4, 4)}},
		{"leading sign", "-5", []Token{num("-5", 0, -5)}},
		{"explicit plus sign", "+5", []Token{num("+5", 0, 5)}},
		{"sign attached after operator", "3 - -4", []Token{num("3", 0, 3), op('-', 2), num("-4", 4, -4)}},
		{"sign after number is an operator", "3 -4", []Token{num("3", 0, 3), op('-', 2), num("4", 3, 4)}},
		{"no spaces", "3-4", []Token{num("3", 0, 3), op('-', 1), num("4", 2, 4)}},
		{"detached sign stays operator", "- 4", []Token{op('-', 0), num("4", 2, 4)}},
		{"leading zeros", "007", []Token{num("007", 0, 7)}},
		{"tokens are not grammar checked", "+ * 3 4", []Token{op('+', 0), op('*', 2), num("3", 4, 3), num("4", 6, 4)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Tokenize(tt.input)
			if err != nil {
				t.Fatalf("Tokenize(%q) error: %v", tt.input, err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Tokenize(%q)\n got %+v\nwant %+v", tt.input, got, tt.want)
			}
		})
	}
}

func TestTokenizeInt32Bounds(t *testing.T) {
	got, err := Tokenize("2147483647 + -2147483648")
	if err != nil {
		t.Fatal(err)
	}
	if got[0].Number != 2147483647 || got[2].Number != -2147483648 {
		t.Errorf("unexpected values: %+v", got)
	}
}

func TestTokenizeErrors(t *testing.T) {
	for _, input := range []string{
		"3 & 4", "abc", "3.5", "(1)", "1 + é", "2147483648", "1 + -2147483649", "99999999999999999999",
	} {
		if got, err := Tokenize(input); err == nil {
			t.Errorf("Tokenize(%q) expected error, got %+v", input, got)
		}
	}
}
