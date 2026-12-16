package company

import "fmt"

//C1
type Employee interface {
	GetDetails() string
}

//C2
type FullTimeEmployee struct {
	ID            int
	Name          string
	MonthlySalary float64
}

func (f FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Full-Time | %s | Salary: %.2f", f.Name, f.MonthlySalary)
}

type PartTimeEmployee struct {
	ID          int
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (p PartTimeEmployee) GetDetails() string {
	salary := p.HourlyRate * p.HoursWorked
	return fmt.Sprintf("Part-Time | %s | Salary: %.2f", p.Name, salary)
}

//C3
type Company struct {
	employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{employees: make(map[uint64]Employee)}
}

//C4
func (c *Company) AddEmployee(id uint64, e Employee) error {
	if _, exists := c.employees[id]; exists {
		return fmt.Errorf("ID %d already exists", id)
	}
	c.employees[id] = e
	return nil
}

//C5
func (c *Company) ListEmployees() {
	if len(c.employees) == 0 {
		fmt.Println("No employees.")
		return
	}
	for id, emp := range c.employees {
		fmt.Printf("ID: %d | %s\n", id, emp.GetDetails())
	}
}
