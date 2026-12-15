package company

import "fmt"

type Employee interface {
	GetDetails() string
}

type FullTimeEmployee struct {
	ID            uint64
	Name          string
	MonthlySalary float64
}

func (f FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf(
		"Full-Time | ID: %d | Name: %s | Monthly Salary: %.2f",
		f.ID,
		f.Name,
		f.MonthlySalary,
	)
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (p PartTimeEmployee) GetDetails() string {
	totalPay := p.HourlyRate * p.HoursWorked
	return fmt.Sprintf(
		"Part-Time | ID: %d | Name: %s | Rate: %.2f | Hours: %.2f | Pay: %.2f",
		p.ID,
		p.Name,
		p.HourlyRate,
		p.HoursWorked,
		totalPay,
	)
}

type Company struct {
	employees map[uint64]Employee
}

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

func (c *Company) ListEmployees() {
	for _, e := range c.employees {
		fmt.Println(e.GetDetails())
	}
}

func RunDemo() {
	comp := NewCompany()

	ft := FullTimeEmployee{
		ID:            1,
		Name:          "Aliya",
		MonthlySalary: 450000,
	}
	pt := PartTimeEmployee{
		ID:          2,
		Name:        "Timur",
		HourlyRate:  3500,
		HoursWorked: 80,
	}

	if err := comp.AddEmployee(ft.ID, ft); err != nil {
		fmt.Println("Error:", err)
	}
	if err := comp.AddEmployee(pt.ID, pt); err != nil {
		fmt.Println("Error:", err)
	}

	if err := comp.AddEmployee(ft.ID, FullTimeEmployee{
		ID:            ft.ID,
		Name:          "Duplicate",
		MonthlySalary: 100000,
	}); err != nil {
		fmt.Println("Expected error:", err)
	}

	fmt.Println("\nCompany Employees")
	comp.ListEmployees()
}
