package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/llir/llvm/ir"
	"github.com/llir/llvm/ir/constant"
	"github.com/llir/llvm/ir/types"
	"github.com/llir/llvm/ir/value"
)

func main() {
	if err := run(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(r io.Reader, w io.Writer) error {
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.TrimSpace(line) == "" {
			continue
		}

		expression, err := Parse(line)
		if err != nil {
			return err
		}
		module, err := compile(expression)
		if err != nil {
			return err
		}
		if _, err := io.WriteString(w, module.String()); err != nil {
			return fmt.Errorf("error: write LLVM IR: %w", err)
		}
		return nil
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	return errors.New("error: empty expression")
}

func compile(e Expression) (*ir.Module, error) {
	module := ir.NewModule()

	format := module.NewGlobalDef("format", constant.NewCharArrayFromString("%d\n\x00"))
	format.Immutable = true

	printf := module.NewFunc("printf", types.I32, ir.NewParam("format", types.NewPointer(types.I8)))
	printf.Sig.Variadic = true

	main := module.NewFunc("main", types.I32)
	entry := main.NewBlock("main-block")

	var result value.Value = constant.NewInt(types.I32, int64(e.First))
	for _, t := range e.Terms {
		operand := constant.NewInt(types.I32, int64(t.Operand))
		switch t.Op {
		case '+':
			result = entry.NewAdd(result, operand)
		case '-':
			result = entry.NewSub(result, operand)
		case '*':
			result = entry.NewMul(result, operand)
		case '/':
			result = entry.NewSDiv(result, operand)
		default:
			return nil, fmt.Errorf("error: unsupported operator %q", t.Op)
		}
	}

	formatPtr := entry.NewGetElementPtr(
		format.ContentType,
		format,
		constant.NewInt(types.I32, 0),
		constant.NewInt(types.I32, 0),
	)
	entry.NewCall(printf, formatPtr, result)
	entry.NewRet(constant.NewInt(types.I32, 0))

	return module, nil
}
