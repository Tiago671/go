package conceitos

import (
	"fmt"
	"errors"
)

func divide(a, b float64) (float64, error) {
		if b == 0 {
			return 0, errors.New("cannot divide by zero")
		}
		return a / b, nil
}

func ErrorHandling() {
	fmt.Println("Error handling in Go is done using the error type")
	fmt.Println("The error type is an interface that has a single method Error() string")
	fmt.Println("You can create your own error types by implementing the Error() method")

	result, err := divide(10, 0)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Result:", result)
	}

}