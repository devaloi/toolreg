package loader

import (
	"context"

	"github.com/devaloi/toolreg/internal/tool"
)

// CalculatorHandler handles basic arithmetic operations.
var CalculatorHandler = tool.HandlerFunc(func(_ context.Context, params map[string]any) (*tool.Result, error) {
	op, _ := params["operation"].(string)
	a, _ := toFloat(params["a"])
	b, _ := toFloat(params["b"])

	var result float64
	switch op {
	case "add":
		result = a + b
	case "subtract":
		result = a - b
	case "multiply":
		result = a * b
	case "divide":
		if b == 0 {
			return nil, errDivisionByZero
		}
		result = a / b
	default:
		return nil, errUnknownOperation(op)
	}
	return tool.NewResult(result), nil
})

// EchoHandler returns the input as output.
var EchoHandler = tool.HandlerFunc(func(_ context.Context, params map[string]any) (*tool.Result, error) {
	msg, _ := params["message"].(string)
	return tool.NewResult(msg), nil
})

type builtinError string

func (e builtinError) Error() string { return string(e) }

const errDivisionByZero = builtinError("division by zero")

func errUnknownOperation(op string) builtinError {
	return builtinError("unknown operation: " + op)
}

func toFloat(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case float32:
		return float64(n), true
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	}
	return 0, false
}
