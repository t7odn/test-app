package models

import (
	"testing"
	"time"
)

func TestStore_AddAndGetShift(t *testing.T) {
	store := NewStore()
	shift := &Shift{
		ID:         "test-1",
		EmployeeID: "emp-1",
		Date:       time.Now(),
		StartTime:  "09:00",
		EndTime:    "17:00",
		Position:   "レジ",
	}

	store.AddShift(shift)

	retrieved, err := store.GetShift("test-1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if retrieved.ID != shift.ID {
		t.Errorf("expected ID %s, got %s", shift.ID, retrieved.ID)
	}
}

func TestStore_GetShiftNotFound(t *testing.T) {
	store := NewStore()

	_, err := store.GetShift("non-existent")
	if err != ErrShiftNotFound {
		t.Errorf("expected ErrShiftNotFound, got %v", err)
	}
}

func TestStore_GetAllShifts(t *testing.T) {
	store := NewStore()
	shift1 := &Shift{ID: "1", EmployeeID: "emp-1", Date: time.Now(), StartTime: "09:00", EndTime: "17:00", Position: "レジ"}
	shift2 := &Shift{ID: "2", EmployeeID: "emp-2", Date: time.Now(), StartTime: "10:00", EndTime: "18:00", Position: "ホール"}

	store.AddShift(shift1)
	store.AddShift(shift2)

	shifts := store.GetAllShifts()
	if len(shifts) != 2 {
		t.Errorf("expected 2 shifts, got %d", len(shifts))
	}
}

func TestStore_UpdateShift(t *testing.T) {
	store := NewStore()
	shift := &Shift{
		ID:         "test-1",
		EmployeeID: "emp-1",
		Date:       time.Now(),
		StartTime:  "09:00",
		EndTime:    "17:00",
		Position:   "レジ",
	}

	store.AddShift(shift)

	updatedShift := &Shift{
		ID:         "test-1",
		EmployeeID: "emp-2",
		Date:       time.Now(),
		StartTime:  "10:00",
		EndTime:    "18:00",
		Position:   "ホール",
	}

	err := store.UpdateShift(updatedShift)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	retrieved, _ := store.GetShift("test-1")
	if retrieved.EmployeeID != "emp-2" {
		t.Errorf("expected EmployeeID emp-2, got %s", retrieved.EmployeeID)
	}
}

func TestStore_DeleteShift(t *testing.T) {
	store := NewStore()
	shift := &Shift{ID: "test-1", EmployeeID: "emp-1", Date: time.Now(), StartTime: "09:00", EndTime: "17:00", Position: "レジ"}

	store.AddShift(shift)

	err := store.DeleteShift("test-1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	_, err = store.GetShift("test-1")
	if err != ErrShiftNotFound {
		t.Errorf("expected ErrShiftNotFound after deletion, got %v", err)
	}
}

func TestStore_AddAndGetEmployee(t *testing.T) {
	store := NewStore()
	employee := &Employee{
		ID:   "emp-1",
		Name: "田中太郎",
	}

	store.AddEmployee(employee)

	retrieved, err := store.GetEmployee("emp-1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if retrieved.Name != employee.Name {
		t.Errorf("expected Name %s, got %s", employee.Name, retrieved.Name)
	}
}

func TestStore_GetAllEmployees(t *testing.T) {
	store := NewStore()
	employee1 := &Employee{ID: "1", Name: "田中太郎"}
	employee2 := &Employee{ID: "2", Name: "佐藤花子"}

	store.AddEmployee(employee1)
	store.AddEmployee(employee2)

	employees := store.GetAllEmployees()
	if len(employees) != 2 {
		t.Errorf("expected 2 employees, got %d", len(employees))
	}
}
