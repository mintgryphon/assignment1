package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/mintgryphon/assignment1/bank"
	"github.com/mintgryphon/assignment1/company"
	"github.com/mintgryphon/assignment1/library"
	"github.com/mintgryphon/assignment1/shapes"
)

func main() {
	lib := library.NewLibrary()
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\nMain Menu")
		fmt.Println("1. Library")
		fmt.Println("2. Shapes")
		fmt.Println("3. Company")
		fmt.Println("4. Bank")
		fmt.Println("0. Exit")
		fmt.Print("Choose an option: ")

		line, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Input error:", err)
			return
		}

		switch strings.TrimSpace(line) {
		case "4":
			bank.RunMenu(reader)
		case "3":
			company.RunDemo()
		case "2":
			shapes.PrintShapes()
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
