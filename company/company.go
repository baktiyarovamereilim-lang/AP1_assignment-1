package company

import (
	"errors"
	"fmt"
	"sort"
)

// Employee defines a common interface for all employee types.
type Employee interface {
	GetDetails() string
}

// FullTimeEmployee represents a salaried full-time employee.
type FullTimeEmployee struct {
	ID            uint64
	Name          string
	Position      string
	MonthlySalary float64
}

// GetDetails returns formatted details for a full-time employee.
func (e FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("[Full-Time] ID: %d | Name: %s | Position: %s | Monthly Salary: $%.2f",
		e.ID, e.Name, e.Position, e.MonthlySalary)
}

// PartTimeEmployee represents an hourly part-time employee.
type PartTimeEmployee struct {
	ID          uint64
	Name        string
	Position    string
	HourlyRate  float64
	HoursWorked float64
}

// GetDetails returns formatted details for a part-time employee.
func (e PartTimeEmployee) GetDetails() string {
	totalPay := e.HourlyRate * e.HoursWorked
	return fmt.Sprintf("[Part-Time] ID: %d | Name: %s | Position: %s | Rate: $%.2f/hr | Hours: %.1f | Total Pay: $%.2f",
		e.ID, e.Name, e.Position, e.HourlyRate, e.HoursWorked, totalPay)
}

// Company stores employees in a map keyed by employee ID.
type Company struct {
	Employees map[uint64]Employee
}

// NewCompany creates and initializes a new Company.
func NewCompany() *Company {
	return &Company{
		Employees: make(map[uint64]Employee),
	}
}

// AddEmployee adds an employee to the company with the given unique ID.
func (c *Company) AddEmployee(id uint64, e Employee) error {
	if c.Employees == nil {
		c.Employees = make(map[uint64]Employee)
	}
	if id == 0 {
		return errors.New("employee ID must be greater than 0")
	}
	if e == nil {
		return errors.New("employee cannot be nil")
	}
	if _, exists := c.Employees[id]; exists {
		return fmt.Errorf("employee with ID %d already exists", id)
	}

	c.Employees[id] = e
	return nil
}

// ListEmployees prints the details of all employees sorted by ID.
func (c *Company) ListEmployees() {
	if len(c.Employees) == 0 {
		fmt.Println("No employees in the company.")
		return
	}

	ids := make([]uint64, 0, len(c.Employees))
	for id := range c.Employees {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool {
		return ids[i] < ids[j]
	})

	fmt.Println("\n--- Company Employees ---")
	for _, id := range ids {
		fmt.Println(c.Employees[id].GetDetails())
	}
}

// RunDemo demonstrates adding and listing full-time and part-time employees.
func RunDemo() {
	comp := NewCompany()

	samples := []struct {
		id  uint64
		emp Employee
	}{
		{
			id: 1,
			emp: FullTimeEmployee{
				ID:            1,
				Name:          "Amina Nur",
				Position:      "Backend Developer",
				MonthlySalary: 4200.00,
			},
		},
		{
			id: 2,
			emp: PartTimeEmployee{
				ID:          2,
				Name:        "Daniyar Bek",
				Position:    "QA Tester",
				HourlyRate:  22.50,
				HoursWorked: 80,
			},
		},
		{
			id: 3,
			emp: FullTimeEmployee{
				ID:            3,
				Name:          "Timur Alimov",
				Position:      "DevOps Engineer",
				MonthlySalary: 4800.00,
			},
		},
		{
			id: 4,
			emp: PartTimeEmployee{
				ID:          4,
				Name:        "Sofia Kim",
				Position:    "UI/UX Assistant",
				HourlyRate:  25.00,
				HoursWorked: 64.5,
			},
		},
	}

	for _, s := range samples {
		if err := comp.AddEmployee(s.id, s.emp); err != nil {
			fmt.Printf("Error adding employee %d: %v\n", s.id, err)
		}
	}

	comp.ListEmployees()
}
