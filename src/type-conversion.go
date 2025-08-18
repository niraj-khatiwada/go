package src

import (
	"fmt"
	"strconv"
)

func typeConversion() {
	// Float to Integer
	v1 := 1.2
	fmt.Println(int(v1)) // 1

	// String to Integer
	v2 := "1000"
	num, err := strconv.Atoi(v2)
	// num, err := strconv.ParseInt(v2, 0, 0)
	if err != nil {
		fmt.Println("Cannot convert the string to integer")
		return
	}
	fmt.Println(num) // 1000

	// String to Float
	v3 := "1.2"
	if fl, err := strconv.ParseFloat(v3, 0); err == nil {
		fmt.Println(fl)
	}

	// Integer/Float to String
	intStr := fmt.Sprint(1)
	fmt.Println(intStr)
	floatStr := fmt.Sprint(1.2)
	fmt.Println(floatStr)

}
