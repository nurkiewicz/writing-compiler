// Flat arithmetic expressions such as "2 + 3 * 4" are parsed in two stages.
// There is deliberately no operator precedence: operators apply left to right.
//
// Tokenize turns text into tokens, and ParseTokens
// checks the number, operator, number, ... shape and builds an Expression.
package main

import (
	"errors"
	"fmt"
)

// Expression is First followed by Terms applied left to right.
type Expression struct {
	First int32
	Terms []Term
}

type Term struct {
	Op      byte
	Operand int32
}

// Parse tokenizes and parses a single expression line.
func Parse(line string) (Expression, error) {
	tokens, err := Tokenize(line)
	if err != nil {
		return Expression{}, err
	}
	return ParseTokens(tokens)
}

// ParseTokens expects tokens in the form: number (operator number)*.
func ParseTokens(tokens []Token) (Expression, error) {
	if len(tokens) == 0 {
		return Expression{}, errors.New("error: empty expression")
	}

	first, err := expectNumber(tokens, 0)
	if err != nil {
		return Expression{}, err
	}
	result := Expression{First: first}

	for i := 1; i < len(tokens); i += 2 {
		op := tokens[i]
		if op.Kind != OperatorToken {
			return Expression{}, fmt.Errorf("error: expected operator at position %d, got %q", op.Pos, op.Text)
		}
		operand, err := expectNumber(tokens, i+1)
		if err != nil {
			return Expression{}, err
		}
		result.Terms = append(result.Terms, Term{Op: op.Op, Operand: operand})
	}
	return result, nil
}

func expectNumber(tokens []Token, i int) (int32, error) {
	if i >= len(tokens) {
		return 0, errors.New("error: unexpected end of expression, expected integer")
	}
	t := tokens[i]
	if t.Kind != NumberToken {
		return 0, fmt.Errorf("error: expected integer at position %d, got %q", t.Pos, t.Text)
	}
	return t.Number, nil
}
