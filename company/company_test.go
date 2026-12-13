package company

import (
	"strings"
	"testing"
)

func TestCompanyAddAndDetails(t *testing.T) {
	comp := NewCompany()

	ft := FullTimeEmployee{
		ID:            1,
		Name:          "Amina Nur",
		Position:      "Backend Developer",
		MonthlySalary: 4200,
	}
	pt := PartTimeEmployee{
		ID:          2,
		Name:        "Daniyar Bek",
		Position:    "QA Tester",
		HourlyRate:  20,
		HoursWorked: 50,
	}

	if err := comp.AddEmployee(1, ft); err != nil {
		t.Fatalf("AddEmployee failed for full-time employee: %v", err)
	}
	if err := comp.AddEmployee(2, pt); err != nil {
		t.Fatalf("AddEmployee failed for part-time employee: %v", err)
	}

	if len(comp.Employees) != 2 {
		t.Fatalf("expected 2 employees, got %d", len(comp.Employees))
	}

	ftDetails := comp.Employees[1].GetDetails()
	if !strings.Contains(ftDetails, "Amina Nur") || !strings.Contains(ftDetails, "4200.00") {
		t.Errorf("unexpected full-time details: %s", ftDetails)
	}

	ptDetails := comp.Employees[2].GetDetails()
	if !strings.Contains(ptDetails, "Daniyar Bek") || !strings.Contains(ptDetails, "1000.00") {
		t.Errorf("unexpected part-time details: %s", ptDetails)
	}
}

func TestCompanyEdgeCases(t *testing.T) {
	comp := NewCompany()

	ft := FullTimeEmployee{ID: 1, Name: "Test User", Position: "Engineer", MonthlySalary: 3000}

	if err := comp.AddEmployee(0, ft); err == nil {
		t.Error("expected error for ID 0, got nil")
	}
	if err := comp.AddEmployee(1, nil); err == nil {
		t.Error("expected error for nil employee, got nil")
	}
	if err := comp.AddEmployee(1, ft); err != nil {
		t.Fatalf("unexpected error adding valid employee: %v", err)
	}
	if err := comp.AddEmployee(1, ft); err == nil {
		t.Error("expected error for duplicate employee ID, got nil")
	}
}
