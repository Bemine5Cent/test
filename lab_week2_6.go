package main

import (
	"fmt"
)

func xorEncrypt(text string, key byte) string {
	result := make([]byte, len(text)) 

	for i := 0; i < len(text); i++ {
		result[i] = text[i] ^ key 
	}

	return string(result) 
}

func main() {
	var text string
	var key string

	fmt.Println("===== XOR Encryption / Decryption =====")
	fmt.Print("Enter plaintext: ")
	fmt.Scanln(&text)

	fmt.Print("Enter single-character key: ")
	fmt.Scanln(&key)

	k := key[0]

	cipher := xorEncrypt(text, k)
	fmt.Println("\nEncrypted text (cipher):", cipher)

	plain := xorEncrypt(cipher, k)
	fmt.Println("Decrypted text (original):", plain)
}
