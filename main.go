package main

import (
	"fmt"

	"github.com/allazhar/assignment1/company"
	"github.com/allazhar/assignment1/library"
	"github.com/allazhar/assignment1/shapes"
)

func main() {
	lib := library.NewLibrary()
	com := company.NewCompany()
	for {
		fmt.Println("\n1 Library  2 Shapes  3 Company  4 Bank  0 Exit")
		var choice int
		fmt.Print("> ")
		fmt.Scan(&choice)

		switch choice {
		case 1:
			lib.RunMenu()
		case 2:
			shapes.PrintShapes()
		case 3:
			com.RunMenu()
		case 4:
			fmt.Println("Bank not implemented yet.")
		case 0:
			fmt.Println("Bye!")
			return
		default:
			fmt.Println("Wrong option")
		}
	}
}
