package LeetCode1844ReplaceAllDigitsWithCharacters

import "fmt"

func replaceDigits(s string) string {
	length := len(s)
	bytes := []byte(s)
	for i := 0; i < length-1; i += 2 {
		bytes[i] = s[i]
		bytes[i+1] = byte(shift(s[i], byte(rune(s[i+1])-'0')))
	}
	return string(bytes)
}
func shift(c byte, delta byte) byte {
	return byte(c) + byte(delta)
}
func Calculate() {
	s := "a1c1e1"
	fmt.Println(replaceDigits(s))
}
