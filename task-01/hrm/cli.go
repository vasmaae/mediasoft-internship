package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

const (
	actionExit = iota
	actionCreate
	actionFind
	actionRemove
	actionList
)

type CLI struct {
	input  *bufio.Reader
	output io.Writer
	repo   EmployeeRepository
}

func NewCLI(input io.Reader, output io.Writer, repo EmployeeRepository) *CLI {
	return &CLI{
		input:  bufio.NewReader(input),
		output: output,
		repo:   repo,
	}
}

func (cli *CLI) Run() {
	for {
		cli.printMenu()

		action, err := cli.readInt("Выберите действие: ")
		if errors.Is(err, io.EOF) {
			return
		}
		if err != nil {
			cli.printError("Ошибка", err)
			continue
		}

		if action == actionExit {
			fmt.Fprintln(cli.output, "До свидания!")
			return
		}

		if err := cli.execute(action); err != nil && !errors.Is(err, io.EOF) {
			cli.printError("Ошибка", err)
		}
		fmt.Fprintln(cli.output)
	}
}

func (cli *CLI) execute(action int) error {
	switch action {
	case actionCreate:
		return cli.createEmployee()
	case actionFind:
		return cli.findEmployee()
	case actionRemove:
		return cli.removeEmployee()
	case actionList:
		cli.printEmployees(cli.repo.GetAllEmployees())
		return nil
	default:
		return ErrUnknownAction
	}
}

func (cli *CLI) createEmployee() error {
	name, err := cli.readText("Имя: ")
	if err != nil {
		return err
	}
	age, err := cli.readInt("Возраст: ")
	if err != nil {
		return err
	}
	position, err := cli.readText("Должность: ")
	if err != nil {
		return err
	}
	salary, err := cli.readInt("Зарплата: ")
	if err != nil {
		return err
	}

	employee, err := cli.repo.CreateEmployee(CreateEmployee{
		Name:     name,
		Age:      age,
		Position: position,
		Salary:   salary,
	})
	if err != nil {
		return err
	}

	fmt.Fprintf(cli.output, "Сотрудник добавлен, ID: %d\n", employee.Id)
	return nil
}

func (cli *CLI) findEmployee() error {
	id, err := cli.readInt("ID сотрудника: ")
	if err != nil {
		return err
	}

	employee, err := cli.repo.GetEmployee(id)
	if err != nil {
		return err
	}

	cli.printEmployees([]Employee{employee})
	return nil
}

func (cli *CLI) removeEmployee() error {
	id, err := cli.readInt("ID сотрудника: ")
	if err != nil {
		return err
	}
	if err := cli.repo.RemoveEmployee(id); err != nil {
		return err
	}

	fmt.Fprintln(cli.output, "Сотрудник удалён.")
	return nil
}

func (cli *CLI) printMenu() {
	fmt.Fprintln(cli.output, "Микро HRM")
	fmt.Fprintln(cli.output, "1. Добавить сотрудника")
	fmt.Fprintln(cli.output, "2. Найти сотрудника")
	fmt.Fprintln(cli.output, "3. Удалить сотрудника")
	fmt.Fprintln(cli.output, "4. Показать всех сотрудников")
	fmt.Fprintln(cli.output, "0. Выйти")
}

func (cli *CLI) printEmployees(employees []Employee) {
	if len(employees) == 0 {
		fmt.Fprintln(cli.output, "Список сотрудников пуст.")
		return
	}

	fmt.Fprintln(cli.output, "ID\tИмя\tВозраст\tДолжность\tЗарплата")
	for _, employee := range employees {
		fmt.Fprintf(
			cli.output,
			"%d\t%s\t%d\t%s\t%d\n",
			employee.Id,
			employee.Name,
			employee.Age,
			employee.Position,
			employee.Salary,
		)
	}
}

func (cli *CLI) readText(prompt string) (string, error) {
	fmt.Fprint(cli.output, prompt)

	value, err := cli.input.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", err
	}

	value = strings.TrimSpace(value)
	if value != "" {
		return value, nil
	}
	if errors.Is(err, io.EOF) {
		return "", io.EOF
	}
	return "", ErrEmptyValue
}

func (cli *CLI) readInt(prompt string) (int, error) {
	value, err := cli.readText(prompt)
	if err != nil {
		return 0, err
	}

	number, err := strconv.Atoi(value)
	if err != nil {
		return 0, ErrExpectedInt
	}
	return number, nil
}

func (cli *CLI) printError(prefix string, err error) {
	fmt.Fprintf(cli.output, "%s: %v\n\n", prefix, err)
}
