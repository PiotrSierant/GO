package calc

import "fmt"

func Add(a, b int) int {
	return a + b
}

func Divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("dzielenie przez zero")
	}
	return a / b, nil
}

func IncrementByRef(value *int) {
	*value++
}
