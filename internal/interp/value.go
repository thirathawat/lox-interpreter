package interp

import (
	"fmt"
	"math"
	"strconv"
)

func isTruthy(value any) bool {
	return value != nil && value != false
}

// format returns the text that a program prints for value.
func format(value any) string {
	switch v := value.(type) {
	case nil:
		return "nil"
	case bool:
		return strconv.FormatBool(v)
	case float64:
		return formatNumber(v)
	case string:
		return v
	case clock:
		return "<native fn>"
	case *function:
		return fmt.Sprintf("<fn %s>", v.declaration.Name.Lexeme)
	case *class:
		return v.name
	case *instance:
		return v.class.name + " instance"
	default:
		panic(fmt.Sprintf("unexpected value %T", v))
	}
}

func formatNumber(number float64) string {
	switch {
	case math.IsInf(number, 1):
		return "Infinity"
	case math.IsInf(number, -1):
		return "-Infinity"
	default:
		return strconv.FormatFloat(number, 'f', -1, 64)
	}
}
