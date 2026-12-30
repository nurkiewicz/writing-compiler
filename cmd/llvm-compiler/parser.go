// Flat arithmetic expressions such as "2 + 3 * 4" are parsed with one regex.
// There is deliberately no operator precedence: operators apply left to right.
package main

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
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

const (
	ws       = `\s*`
	number   = `[+-]?\d+`
	operator = `[+\-*/]`
	term     = ws + `(` + operator + `)` + ws + `(` + number + `)`
)

var (
	exprRegex = regexp.MustCompile(`^` + ws + `(` + number + `)((?:` + term + `)*)` + ws + `$`)
	termRegex = regexp.MustCompile(term)
)

func Parse(line string) (Expression, error) {
	matches := exprRegex.FindStringSubmatch(line)
	if matches == nil {
		if strings.TrimSpace(line) == "" {
			return Expression{}, errors.New("error: empty expression")
		}
		return Expression{}, fmt.Errorf("error: expected \"integer (op integer)*\", got %q", line)
	}

	first, err := parseInt32(matches[1])
	if err != nil {
		return Expression{}, err
	}
	result := Expression{First: first}
	for _, m := range termRegex.FindAllStringSubmatch(matches[2], -1) {
		operand, err := parseInt32(m[2])
		if err != nil {
			return Expression{}, err
		}
		result.Terms = append(result.Terms, Term{Op: m[1][0], Operand: operand})
	}
	return result, nil
}

func parseInt32(value string) (int32, error) {
	n, err := strconv.ParseInt(value, 10, 32)
	if err != nil {
		return 0, fmt.Errorf("error: invalid 32-bit signed integer %q", value)
	}
	return int32(n), nil
}
