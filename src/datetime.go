package src

import (
	"fmt"
	"time"
)

func datetime() {
	now := time.Now()
	fmt.Printf("Now = %s\n", now)
	fmt.Printf("Date = %d/%d/%d\n", now.Month(), now.Day(), now.Year())
	fmt.Printf("Time = %d:%d:%d\n", now.Hour(), now.Minute(), now.Day())
	fmt.Printf("UTC = %s\n", now.UTC())
	fmt.Printf("Milliseconds since epoch = %d\n", now.UnixMilli())

}
