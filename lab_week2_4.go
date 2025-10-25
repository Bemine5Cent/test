package main

import (
	"fmt"
)


func add(a, b float64) float64 {
	return a + b
}

func sub(a, b float64) float64 {
	return a - b
}

func mul(a, b float64) float64 {
	return a * b
}

func div(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("division by zero")
	}
	return a / b, nil
}

func mod(a, b int) (int, error) {
	if b == 0 {
		return 0, fmt.Errorf("division by zero")
	}
	return a % b, nil
}

func main() {
	for {
		fmt.Println("===== Mini Calculator =====")
		fmt.Println("1) Add  2) Sub  3) Mul  4) Div  5) Mod  6) Exit")
		fmt.Print("Choose: ")

		var choice int
		fmt.Scan(&choice)

		if choice == 6 {
			fmt.Println("Exiting program... Goodbye!")
			break
		}

		var a, b float64

		fmt.Print("Enter a: ")
		fmt.Scan(&a)
		fmt.Print("Enter b: ")
		fmt.Scan(&b)

		switch choice {
		case 1:
			fmt.Println("Result:", add(a, b))

		case 2:
			fmt.Println("Result:", sub(a, b))

		case 3:
			fmt.Println("Result:", mul(a, b))

		case 4:
			result, err := div(a, b)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Result:", result)
			}

		case 5:
			result, err := mod(int(a), int(b))
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Result:", result)
			}

		default:
			fmt.Println("Invalid choice! Please enter 1–6.")
		}

		fmt.Println() 
	}
}
