package src

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	var r rune = 'a'

	rr := fmt.Sprint(r)
	fmt.Println(rr)

	str := "abcde"
	fmt.Printf("Count = %d\n", utf8.RuneCountInString(str))

	for i, r := range str {
		fmt.Printf("%d %d %c %#U\n", i, r, r, r)
	}

	str2 := "niraj"
	runeStr := []rune(str2) // string is an array of runes
	fmt.Println(runeStr)
	for _, item := range runeStr {
		fmt.Println(item, string(item))
	}

	bytes := []byte{'n', 'i', 'r', 'a', 'j'}
	fmt.Println(bytes)
	fmt.Println(string(bytes))
}
