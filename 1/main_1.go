package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

func main() {
	var numDecimal int = 42           // Десятичная система
	var numOctal int = 052            // Восьмеричная система
	var numHexadecimal int = 0x2A     // Шестнадцатиричная система
	var pi float64 = 3.14             // Тип float64
	var name string = "Golang"        // Тип string
	var isActive bool = true          // Тип bool
	var complexNum complex64 = 1 + 2i // Тип complex64

	fmt.Printf("%T\n", numDecimal)
	fmt.Printf("%T\n", numOctal)
	fmt.Printf("%T\n", numHexadecimal)
	fmt.Printf("%T\n", pi)
	fmt.Printf("%T\n", name)
	fmt.Printf("%T\n", isActive)
	fmt.Printf("%T\n", complexNum)

	mergedValues := fmt.Sprintf(
		"%d %d %d %g %s %t %g",
		numDecimal, numOctal, numHexadecimal, pi, name, isActive, complexNum,
	)

	runes := []rune(mergedValues)

	hashedRunes := hash(runes, "go-2024")

	fmt.Println(hex.EncodeToString(hashedRunes[:]))
}

func hash(runes []rune, salt string) [32]byte {
	saltRunes := []rune(salt)
	mid := len(runes) / 2

	withSalt := make([]rune, 0, len(runes)+len(saltRunes))

	withSalt = append(withSalt, runes[:mid]...)
	withSalt = append(withSalt, saltRunes...)
	withSalt = append(withSalt, runes[mid:]...)

	return sha256.Sum256([]byte(string(withSalt)))
}
