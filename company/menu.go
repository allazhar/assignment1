package company

import (
	"fmt"
)

func (c *Company) RunMenu() {
	for {
		fmt.Println("\n1. Add Full-Time  2. Add Part-Time  3. List  0. Back")
		var choice int
		fmt.Print("> ")
		fmt.Scan(&choice)

		switch choice {
		case 1:
			var id uint64
			var name string
			var salary float64

			fmt.Print("ID: ")
			fmt.Scan(&id)
			fmt.Print("Name: ")
			fmt.Scan(&name)
			fmt.Print("Monthly Salary: ")
			fmt.Scan(&salary)

			emp := FullTimeEmployee{
				ID:            int(id),
				Name:          name,
				MonthlySalary: salary,
			}
			if err := c.AddEmployee(id, emp); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Full-time employee added.")
			}

		case 2:
			var id uint64
			var name string
			var rate, hours float64

			fmt.Print("ID: ")
			fmt.Scan(&id)
			fmt.Print("Name: ")
			fmt.Scan(&name)
			fmt.Print("Hourly Rate: ")
			fmt.Scan(&rate)
			fmt.Print("Hours Worked: ")
			fmt.Scan(&hours)

			emp := PartTimeEmployee{
				ID:          int(id),
				Name:        name,
				HourlyRate:  rate,
				HoursWorked: hours,
			}
			if err := c.AddEmployee(id, emp); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Part-time employee added.")
			}

		case 3:
			c.ListEmployees()

		case 0:
			return

		default:
			fmt.Println("Wrong option")
		}
	}
}
