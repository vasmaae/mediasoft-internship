package main

type Employee struct {
	Id       int    // ID
	Name     string // Имя
	Age      int    // Возраст
	Position string // Позиция
	Salary   int    // Зарплата
}

type CreateEmployee struct {
	Name     string // Имя
	Age      int    // Возраст
	Position string // Позиция
	Salary   int    // Зарплата
}
