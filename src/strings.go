package src

import (
	"fmt"
	"reflect"
	"strings"
)

func _strings() {
	str := "Niraj K"

	// Length
	fmt.Printf("Length = %d\n", len(str))

	// Index
	fmt.Printf("Index = %d\n", strings.Index(str, "K"))

	// Replace
	fmt.Println(strings.Replace(str, "Ni", "Su", 1))

	// Contains
	fmt.Println(strings.Contains(str, "Su"))

	// Starts With
	fmt.Println(strings.HasPrefix(str, "N"))

	// Ends With
	fmt.Println(strings.HasSuffix(str, "K"))

	// Casing
	fmt.Println(strings.ToLower(str))
	fmt.Println(strings.ToUpper(str))

	// Trim
	fmt.Println(strings.TrimSpace("   Hello   "))
	fmt.Println(strings.TrimLeft("   Hello   ", " \t\r\n"))
	fmt.Println(strings.TrimRight("   Hello   ", " \t\r\n"))

	// Split
	splitted := strings.Split(str, " ")
	fmt.Println(splitted)
	fmt.Println(reflect.TypeOf(splitted))

}
