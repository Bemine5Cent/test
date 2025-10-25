package main

import "fmt"
// Task_1
func arithmetic() int {
 	a := 5
	a += 1
	fmt.Println(a)
	a -= 1
	fmt.Println(a)
	a *= 2
	fmt.Println(a)
	a /= 2
	fmt.Println(a)
	a %= 3
	fmt.Println(a)	

	return a  
}
func main() {
	fmt.Println("===Task 1: Arithmetic Operators ===")
	arithmetic()
}