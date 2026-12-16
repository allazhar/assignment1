package library

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func readLine(reader *bufio.Reader, prompt string) string {
	fmt.Print(prompt)
	line, _ := reader.ReadString('\n')
	return strings.TrimSpace(line)
}

func (l *Library) RunMenu() {
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n1. Add  2. Borrow  3. Return  4. List  0. Back")
		choice := readLine(reader, "> ")

		switch choice {
		case "1":
			id := readLine(reader, "ID: ")
			title := readLine(reader, "Title: ")
			author := readLine(reader, "Author: ")

			err := l.AddBook(Book{ID: id, Title: title, Author: author})
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book added.")
			}

		case "2":
			id := readLine(reader, "ID: ")
			if err := l.BorrowBook(id); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book borrowed.")
			}

		case "3":
			id := readLine(reader, "ID: ")
			if err := l.ReturnBook(id); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book returned.")
			}

		case "4":
			for _, b := range l.ListAvailableBooks() {
				fmt.Println(b.ID, "|", b.Title, "|", b.Author)
			}

		case "0":
			return

		default:
			fmt.Println("Wrong option")
		}
	}
}
