package main

import "fmt"
// Task_2
func logical_op()  {
	var b, c int
	fmt.Print("Enter first number (b): ")
	fmt.Scan(&b)
 	fmt.Print("Enter second number (c): ")
	fmt.Scan(&c)	
	both_positive := (b > 0) && (c > 0)
	fmt.Println("\nBoth numbers are positive:", both_positive)
	greater_than := (b > c) || (c > b)
	fmt.Println("\nOne greater than the other:", greater_than)
	not_equal := !(b == c)
	fmt.Println("\nNot Equal to:", not_equal)
}

func main() {
	fmt.Println("===Task 2: Logical Operators ===")
	logical_op()
}