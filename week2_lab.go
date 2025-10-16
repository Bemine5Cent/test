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
// Task_2
func logical_op()  {
	var b, c int
	fmt.Print("Enter first number (b): ")
	fmt.Scan(&b)
 	fmt.Print("Enter second number (c): ")
	fmt.Scan(&c)	
	both_positive := (b > 0) && (c > 0)
	fmt.Println("\nBoth numbers are positive:", both_positive)
	greater_than := (b > 0 ) || (c > 0)
	fmt.Println("\nOne greater than the other:", greater_than)
}
func main() {
	fmt.Println("===Task 1: Arithmetic Operators ===")
	arithmetic()
	fmt.Println("===Task 2: Logical Operators ===")
	logical_op()
}

