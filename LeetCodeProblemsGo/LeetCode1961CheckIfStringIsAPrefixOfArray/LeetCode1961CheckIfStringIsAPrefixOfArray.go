package LeetCode1961CheckIfStringIsAPrefixOfArray

func isPrefixString(s string, words []string) bool {
	counter := 0
	length := len(s)
	for _, word := range words {
		for i, c := range word {
			if counter >= length {
				if i == 0 {
					return true
				}
				return false
			}
			if c != rune(s[counter]) {
				return false
			}
			counter++
		}
	}
	return counter == length
}
