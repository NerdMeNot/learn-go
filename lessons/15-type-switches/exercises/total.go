package total

import "fmt"

// Total adds up values that hold numbers: int, int64 or float64. Anything
// else, nil included, gives an error naming its type, such as
// "cannot add string" or "cannot add <nil>".
func Total(values []any) (float64, error) {
	_ = fmt.Errorf
	panic("TODO: loop with a type switch: case int, case int64, case float64, default returns fmt.Errorf(\"cannot add %T\", v)")
}
