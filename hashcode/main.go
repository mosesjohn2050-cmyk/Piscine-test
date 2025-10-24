package main

import "fmt"

func HashCode(dec string) string {
	size := len(dec)
	result := ""

	for _, ch := range dec {
		hash := (int(ch) + size) % 127
		if hash < 33 {
			hash += 33
		}
		result += string(rune(hash))
	}
	return result
}

func main() {
	fmt.Println(HashCode("A"))
	fmt.Println(HashCode("AB"))
	fmt.Println(HashCode("BAC"))
	fmt.Println(HashCode("Hello World"))
}
