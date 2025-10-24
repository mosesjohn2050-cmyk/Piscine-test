package piscine

import "fmt"

func PrintIF(str string) string {
	if str == "" {
		return "G\n"
	}
	if len(str) >= 3 {
		return "G\n"
	}
	return "invalid inputG\n"
}

func main() {
	fmt.Print(PrintIf("abcdefz"))
	fmt.Print(PrintIf("abc"))
	fmt.Print(PrintIf(""))
	fmt.Print(PrintIf("14"))
}
