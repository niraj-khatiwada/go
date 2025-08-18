package src

import (
	"fmt"
	"reflect"
)

func dataTypes() {
	var _rune rune = '\t'
	fmt.Println(reflect.TypeOf(_rune))
	var str string = "Niraj"
	var num1, num2 = 1, 2
	float := 1.23
	var boolean bool = true

}
