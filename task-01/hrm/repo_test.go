package main

import (
	"errors"
	"testing"
)

func TestRepoCreateAndGetEmployee(t *testing.T) {
	repo := NewRepo()

	created, err := repo.CreateEmployee(CreateEmployee{
		Name:     "Иван",
		Age:      25,
		Position: "Разработчик",
		Salary:   100_000,
	})
	if err != nil {
		t.Fatalf("CreateEmployee() error = %v", err)
	}
	if created.Id != 1 {
		t.Fatalf("CreateEmployee() ID = %d, want 1", created.Id)
	}

	got, err := repo.GetEmployee(created.Id)
	if err != nil {
		t.Fatalf("GetEmployee() error = %v", err)
	}
	if got != created {
		t.Errorf("GetEmployee() = %+v, want %+v", got, created)
	}
}

func TestRepoAddEmployeeRejectsInvalidAndDuplicate(t *testing.T) {
	repo := NewRepo()

	if err := repo.AddEmployee(Employee{}); !errors.Is(err, ErrInvalidEmployee) {
		t.Errorf("AddEmployee(Employee{}) error = %v, want %v", err, ErrInvalidEmployee)
	}

	employee := Employee{Id: 10, Name: "Анна"}
	if err := repo.AddEmployee(employee); err != nil {
		t.Fatalf("AddEmployee() error = %v", err)
	}
	if err := repo.AddEmployee(employee); !errors.Is(err, ErrEmployeeExists) {
		t.Errorf("duplicate AddEmployee() error = %v, want %v", err, ErrEmployeeExists)
	}

	created, err := repo.CreateEmployee(CreateEmployee{Name: "Пётр"})
	if err != nil {
		t.Fatalf("CreateEmployee() error = %v", err)
	}
	if created.Id != 11 {
		t.Errorf("CreateEmployee() ID = %d, want 11", created.Id)
	}
}

func TestRepoGetAllEmployeesSortedAndIndependent(t *testing.T) {
	repo := NewRepo()
	for _, employee := range []Employee{
		{Id: 7, Name: "Семь"},
		{Id: 2, Name: "Два"},
		{Id: 4, Name: "Четыре"},
	} {
		if err := repo.AddEmployee(employee); err != nil {
			t.Fatalf("AddEmployee(%d) error = %v", employee.Id, err)
		}
	}

	got := repo.GetAllEmployees()
	wantIDs := []int{2, 4, 7}
	for i, wantID := range wantIDs {
		if got[i].Id != wantID {
			t.Errorf("GetAllEmployees()[%d].Id = %d, want %d", i, got[i].Id, wantID)
		}
	}

	got[0].Name = "Изменено"
	stored, err := repo.GetEmployee(2)
	if err != nil {
		t.Fatalf("GetEmployee() error = %v", err)
	}
	if stored.Name != "Два" {
		t.Errorf("stored employee changed through returned pointer: %q", stored.Name)
	}
}

func TestRepoRemoveEmployee(t *testing.T) {
	repo := NewRepo()
	if err := repo.AddEmployee(Employee{Id: 1, Name: "Иван"}); err != nil {
		t.Fatalf("AddEmployee() error = %v", err)
	}

	if err := repo.RemoveEmployee(1); err != nil {
		t.Fatalf("RemoveEmployee() error = %v", err)
	}
	if _, err := repo.GetEmployee(1); !errors.Is(err, ErrEmployeeNotFound) {
		t.Errorf("GetEmployee() after remove error = %v, want %v", err, ErrEmployeeNotFound)
	}
	if err := repo.RemoveEmployee(1); !errors.Is(err, ErrEmployeeNotFound) {
		t.Errorf("second RemoveEmployee() error = %v, want %v", err, ErrEmployeeNotFound)
	}
}

func TestRepoCapacity(t *testing.T) {
	repo := NewRepo()
	for id := 1; id <= size; id++ {
		if err := repo.AddEmployee(Employee{Id: id}); err != nil {
			t.Fatalf("AddEmployee(%d) error = %v", id, err)
		}
	}

	if err := repo.AddEmployee(Employee{Id: size + 1}); !errors.Is(err, ErrRepositoryFull) {
		t.Errorf("AddEmployee() over capacity error = %v, want %v", err, ErrRepositoryFull)
	}
}
