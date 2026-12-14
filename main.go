package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/mintgryphon/assignment1/library"
)

func main() {
	lib := library.NewLibrary()
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\nMain Menu")
		fmt.Println("1. Library")
		fmt.Println("0. Exit")
		fmt.Print("Choose an option: ")

		line, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Input error:", err)
			return
		}

		switch strings.TrimSpace(line) {
		case "1":
			library.RunMenu(lib, reader)
		case "0":
			fmt.Println("Bye!")
			return
		default:
			fmt.Println("Unknown option.")
		}
	}
}
