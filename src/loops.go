package src

import "fmt"

func loops() {
	for i := 1; i < 5; i++ {
		fmt.Println(i)
	}

	// while loop
	i := 1
	for i < 5 {
		fmt.Println(i)
		i += 1
	}

	array := []int{1, 2, 3}

	for _, item := range array {
		fmt.Println(item)
	}
}
