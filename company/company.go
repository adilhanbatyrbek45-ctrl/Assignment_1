package company

import (
	"fmt"
)

type Employee interface {
	GetDetails() string
}

type FullTimeEmployee struct {
	ID            uint64
	Name          string
	MonthlySalary float64
}

func (e FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("ID: %d | Name: %s | Monthly Salary: %.2f",
		e.ID, e.Name, e.MonthlySalary)
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (e PartTimeEmployee) GetDetails() string {
	total := e.HourlyRate * e.HoursWorked

	return fmt.Sprintf("ID: %d | Name: %s | Total Salary: %.2f",
		e.ID, e.Name, total)
}

type Company struct {
	employees map[uint64]Employee
}

// NewCompany creates a company with an empty employee map.
func NewCompany() *Company {
	return &Company{
		employees: make(map[uint64]Employee),
	}
}

func (c *Company) AddEmployee(id uint64, e Employee) error {
	if _, exists := c.employees[id]; exists {
		return fmt.Errorf("employee with ID %d already exists", id)
	}

	c.employees[id] = e
	return nil
}

// ListEmployees prints details of all employees.
func (c *Company) ListEmployees() {
	for _, employee := range c.employees {
		fmt.Println(employee.GetDetails())
	}
}

func Run() {
	company := NewCompany()

	company.AddEmployee(1, FullTimeEmployee{
		ID:            1,
		Name:          "Adil",
		MonthlySalary: 300000,
	})

	company.AddEmployee(2, PartTimeEmployee{
		ID:          2,
		Name:        "Daulet",
		HourlyRate:  2000,
		HoursWorked: 80,
	})

	fmt.Println("\n=== Company Employees ===")
	company.ListEmployees()
}
