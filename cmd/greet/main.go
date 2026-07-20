package main

import (
	"fmt"
	"os"

	"github.com/ricoputrap/greeting"
)

func main() {
	name := greeting.DefaultName
	if len(os.Args) > 1 {
		name = os.Args[1]
	}

	fmt.Println(greeting.Hello(name))
}
