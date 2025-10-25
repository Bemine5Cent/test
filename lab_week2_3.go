package main

import "fmt"

func myAND(a, b int) {
	fmt.Println("a & b =", a&b)
}

func myOR(a, b int) {
	fmt.Println("a | b =", a|b)
}

func myXOR(a, b int) {
	fmt.Println("a ^ b =", a^b)
}

func myNOT(a, b int) {
	fmt.Println("^a =", ^a)
	fmt.Println("^b =", ^b)
}

func myShift(a, b int) {
	fmt.Println("a << 1 =", a<<1)
	fmt.Println("a >> 1 =", a>>1)
	fmt.Println("b << 1 =", b<<1)
	fmt.Println("b >> 1 =", b>>1)
}

func assignmentDemo() {
	fmt.Println("\n=== Assignment Operators Demo ===")
	x := 5
	y := 3

	fmt.Println("Initial values: x =", x, ", y =", y)

	x += y
	fmt.Println("x += y →", x)

	x -= y
	fmt.Println("x -= y →", x)

	x *= y
	fmt.Println("x *= y →", x)

	x /= y
	fmt.Println("x /= y →", x)

	x %= y
	fmt.Println("x %= y →", x)

	x &= y
	fmt.Println("x &= y →", x)

	x |= y
	fmt.Println("x |= y →", x)

	x ^= y
	fmt.Println("x ^= y →", x)

	x <<= 1
	fmt.Println("x <<= 1 →", x)

	x >>= 1
	fmt.Println("x >>= 1 →", x)
}

func main() {
	var a, b int

	fmt.Print("Enter first number (a): ")
	fmt.Scan(&a)
	fmt.Print("Enter second number (b): ")
	fmt.Scan(&b)

	fmt.Println("\n=== Bitwise Operations ===")
	myAND(a, b)
	myOR(a, b)
	myXOR(a, b)
	myNOT(a, b)
	myShift(a, b)

	assignmentDemo()
}
