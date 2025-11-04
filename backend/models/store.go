package models

import (
	"errors"
	"sync"
)

var (
	ErrShiftNotFound    = errors.New("shift not found")
	ErrEmployeeNotFound = errors.New("employee not found")
)

// Store manages the in-memory data storage
type Store struct {
	mu        sync.RWMutex
	shifts    map[string]*Shift
	employees map[string]*Employee
}

// NewStore creates a new Store instance
func NewStore() *Store {
	return &Store{
		shifts:    make(map[string]*Shift),
		employees: make(map[string]*Employee),
	}
}

// AddShift adds a shift to the store
func (s *Store) AddShift(shift *Shift) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.shifts[shift.ID] = shift
}

// GetShift retrieves a shift by ID
func (s *Store) GetShift(id string) (*Shift, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	shift, ok := s.shifts[id]
	if !ok {
		return nil, ErrShiftNotFound
	}
	return shift, nil
}

// GetAllShifts retrieves all shifts
func (s *Store) GetAllShifts() []*Shift {
	s.mu.RLock()
	defer s.mu.RUnlock()
	shifts := make([]*Shift, 0, len(s.shifts))
	for _, shift := range s.shifts {
		shifts = append(shifts, shift)
	}
	return shifts
}

// UpdateShift updates an existing shift
func (s *Store) UpdateShift(shift *Shift) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.shifts[shift.ID]; !ok {
		return ErrShiftNotFound
	}
	s.shifts[shift.ID] = shift
	return nil
}

// DeleteShift removes a shift from the store
func (s *Store) DeleteShift(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.shifts[id]; !ok {
		return ErrShiftNotFound
	}
	delete(s.shifts, id)
	return nil
}

// AddEmployee adds an employee to the store
func (s *Store) AddEmployee(employee *Employee) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.employees[employee.ID] = employee
}

// GetEmployee retrieves an employee by ID
func (s *Store) GetEmployee(id string) (*Employee, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	employee, ok := s.employees[id]
	if !ok {
		return nil, ErrEmployeeNotFound
	}
	return employee, nil
}

// GetAllEmployees retrieves all employees
func (s *Store) GetAllEmployees() []*Employee {
	s.mu.RLock()
	defer s.mu.RUnlock()
	employees := make([]*Employee, 0, len(s.employees))
	for _, employee := range s.employees {
		employees = append(employees, employee)
	}
	return employees
}
