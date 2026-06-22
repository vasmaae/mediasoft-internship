package main

import "sort"

const size = 512

type EmployeeRepository interface {
	CreateEmployee(CreateEmployee) (Employee, error)
	GetEmployee(id int) (Employee, error)
	GetAllEmployees() []Employee
	RemoveEmployee(id int) error
}

type Repo struct {
	employees map[int]Employee
	nextID    int
}

func NewRepo() *Repo {
	return &Repo{
		employees: make(map[int]Employee, size),
		nextID:    1,
	}
}

func (repo *Repo) CreateEmployee(input CreateEmployee) (Employee, error) {
	employee := Employee{
		Id:       repo.nextID,
		Name:     input.Name,
		Age:      input.Age,
		Position: input.Position,
		Salary:   input.Salary,
	}

	if err := repo.AddEmployee(employee); err != nil {
		return Employee{}, err
	}

	return employee, nil
}

func (repo *Repo) AddEmployee(employee Employee) error {
	if employee.Id <= 0 {
		return ErrInvalidEmployee
	}

	if _, exists := repo.employees[employee.Id]; exists {
		return ErrEmployeeExists
	}

	if len(repo.employees) >= size {
		return ErrRepositoryFull
	}

	repo.employees[employee.Id] = employee
	if employee.Id >= repo.nextID {
		repo.nextID = employee.Id + 1
	}

	return nil
}

func (repo *Repo) RemoveEmployee(id int) error {
	if _, ok := repo.employees[id]; ok {
		delete(repo.employees, id)
		return nil
	}

	return ErrEmployeeNotFound
}

func (repo *Repo) GetEmployee(id int) (Employee, error) {
	if employee, ok := repo.employees[id]; ok {
		return employee, nil
	}

	return Employee{}, ErrEmployeeNotFound
}

func (repo *Repo) GetAllEmployees() []Employee {
	employees := make([]Employee, 0, len(repo.employees))
	for _, employee := range repo.employees {
		employees = append(employees, employee)
	}

	sort.Slice(employees, func(i, j int) bool {
		return employees[i].Id < employees[j].Id
	})
	return employees
}
