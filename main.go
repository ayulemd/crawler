package main

import (
	"fmt"
	"os"
)

func main() {
	argsWithProg := os.Args
	argsWithoutProg := argsWithProg[1:]

	switch {
	case len(argsWithoutProg) < 1:
		fmt.Println("no website provided")
		os.Exit(1)
	case len(argsWithoutProg) > 1:
		fmt.Println("too many arguments provided")
		os.Exit(1)
	default:
		fmt.Printf("starting crawl of: %s\n", argsWithoutProg[0])
	}

	fmt.Println(getHTML(argsWithoutProg[0]))
}
