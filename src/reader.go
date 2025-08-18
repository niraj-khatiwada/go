package src

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func reader() {
	fmt.Println("What is your name?")
	reader := bufio.NewReader(os.Stdin)
	name, err := reader.ReadString('\n')
	if err != nil {
		log.Fatalf("Error %s", err)
		return
	}
	fmt.Printf("Hello %s\n", name)

}
