package main

import "fmt"

func main() {

	var numb1, numb2, numb3, numb4, numb5, numb6 int
	var operator string

	fmt.Print("Enter first number: ")
	fmt.Scan(&numb1)

	fmt.Print("\nEnter second number: ")
	fmt.Scan(&numb2)

	fmt.Print("\nPlease Enter the operation (+,-,*,/):")
	fmt.Scan(&operator)

	switch operator {

	case "+":

		numb3 = numb1 + numb2

		fmt.Printf("\n The addition(+) of %d and %d is: %d", numb1, numb2, numb3)

	case "-":

		numb4 = numb1 - numb2

		fmt.Printf("\nThe substraction(-) of '%d' and '%d' is: '%d'", numb1, numb2, numb4)

	case "*":

		numb5 = numb1 * numb2

		fmt.Printf("\nThe Multiplication(*) of %d and %d is: %d ", numb1, numb2, numb5)

	case "/":

		if numb2 == 0 {
			fmt.Print("\nDivision by zero is not allowed\n")
		} else {

			numb6 = numb1 / numb2

			fmt.Printf("\nThe Divison of %d and %d is: %d ", numb1, numb2, numb6)
		}

	default:
		fmt.Printf("invalid operator! ")
	}
}
