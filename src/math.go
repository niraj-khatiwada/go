package src

import (
	"fmt"
	"math"
	"math/rand"
)

func _math() {
	fmt.Println(rand.Int())
	fmt.Println(rand.Intn(10)) // 0-n
	fmt.Println(rand.Float32())
	fmt.Println(rand.Float64())

	fmt.Println(math.Pi)
	fmt.Println(math.Floor(1.2))
	fmt.Println(math.Ceil(1.2))
	fmt.Println(math.Round(1.23))

}
