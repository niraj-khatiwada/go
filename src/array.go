package src

import (
	"fmt"
	"reflect"
)

func array() {
	var classicArray [5]int

	classicArray[0] = 1
	classicArray[1] = 2
	classicArray[2] = 3
	classicArray[3] = 4
	classicArray[4] = 5

	fmt.Println(classicArray, reflect.TypeOf(classicArray))

	// With initializers
	array := []int{1, 2, 3}
	fmt.Println(array, reflect.TypeOf(array))

	fmt.Println(array[2])
	fmt.Printf("Length = %v\n", len(array))

	// Matrix
	matrix := [3][2]int{{1, 2}, {3, 4}, {5, 6}}
	for _, row := range matrix {
		for _, column := range row {
			fmt.Println(column)
		}
	}

}
