package total

import "fmt"

// Total adds up values that hold numbers: int, int64 or float64. Anything
// else, nil included, gives an error naming its type, such as
// "cannot add string" or "cannot add <nil>".
func Total(values []any) (float64, error) {
	sum := 0.0
	for _, v := range values {
		switch x := v.(type) {
		case int:
			sum += float64(x)
		case int64:
			sum += float64(x)
		case float64:
			sum += x
		default:
			return 0, fmt.Errorf("cannot add %T", v)
		}
	}
	return sum, nil
}
