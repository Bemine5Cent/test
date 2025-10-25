package main

import (
	"encoding/base64"
	"encoding/hex"
	"fmt"
)

func toBinary(s string) string {
	binary := ""
	for i := 0; i < len(s); i++ {
		binary += fmt.Sprintf("%08b ", s[i]) 
	}
	return binary
}

func main() {
	var input string

	fmt.Println("===== Binary, Hex, and Base64 Encoding =====")
	fmt.Print("Enter text: ")
	fmt.Scanln(&input)

	binaryOutput := toBinary(input)

	hexOutput := hex.EncodeToString([]byte(input))

	base64Output := base64.StdEncoding.EncodeToString([]byte(input))

	fmt.Println("\nOriginal Text :", input)
	fmt.Println("Binary        :", binaryOutput)
	fmt.Println("Hexadecimal   :", hexOutput)
	fmt.Println("Base64        :", base64Output)
}
