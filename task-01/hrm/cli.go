package main

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"text/tabwriter"
)

const (
	actionExit = iota
	actionCreate
	actionFind
	actionRemove
	actionList
)

const clearScreen = "\033[H\033[2J"

type CLI struct {
	input        *bufio.Reader
	output       io.Writer
	repo         EmployeeRepository
	lastResponse string
}

func NewCLI(input io.Reader, output io.Writer, repo EmployeeRepository) *CLI {
	return &CLI{
		input:        bufio.NewReader(input),
		output:       output,
		repo:         repo,
		lastResponse: "",
	}
}

func (cli *CLI) Run(ctx context.Context) {
	for {
		cli.render()

		action, err := cli.readInt(ctx, "Действие: ")
		if errors.Is(err, context.Canceled) {
			cli.shutdown()
			return
		}
		if errors.Is(err, io.EOF) {
			fmt.Fprintln(cli.output, "Последний ответ:")
			return
		}
		if err != nil {
			cli.lastResponse = formatError(err)
			continue
		}

		if action == actionExit {
			cli.shutdown()
			return
		}

		response, err := cli.execute(ctx, action)
		if errors.Is(err, context.Canceled) {
			cli.shutdown()
			return
		}
		if errors.Is(err, io.EOF) {
			return
		}
		if err != nil {
			cli.lastResponse = formatError(err)
			continue
		}
		cli.lastResponse = response
	}
}

func (cli *CLI) execute(ctx context.Context, action int) (string, error) {
	switch action {
	case actionCreate:
		return cli.createEmployee(ctx)
	case actionFind:
		return cli.findEmployee(ctx)
	case actionRemove:
		return cli.removeEmployee(ctx)
	case actionList:
		return formatEmployees(cli.repo.GetAllEmployees()), nil
	default:
		return "", ErrUnknownAction
	}
}

func (cli *CLI) createEmployee(ctx context.Context) (string, error) {
	name, err := cli.readText(ctx, "Имя: ")
	if err != nil {
		return "", err
	}
	age, err := cli.readInt(ctx, "Возраст: ")
	if err != nil {
		return "", err
	}
	position, err := cli.readText(ctx, "Должность: ")
	if err != nil {
		return "", err
	}
	salary, err := cli.readInt(ctx, "Зарплата: ")
	if err != nil {
		return "", err
	}

	employee, err := cli.repo.CreateEmployee(CreateEmployee{
		Name:     name,
		Age:      age,
		Position: position,
		Salary:   salary,
	})
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("Сотрудник добавлен, ID: %d", employee.Id), nil
}

func (cli *CLI) findEmployee(ctx context.Context) (string, error) {
	id, err := cli.readInt(ctx, "ID сотрудника: ")
	if err != nil {
		return "", err
	}

	employee, err := cli.repo.GetEmployee(id)
	if err != nil {
		return "", err
	}

	return formatEmployees([]Employee{employee}), nil
}

func (cli *CLI) removeEmployee(ctx context.Context) (string, error) {
	id, err := cli.readInt(ctx, "ID сотрудника: ")
	if err != nil {
		return "", err
	}
	if err := cli.repo.RemoveEmployee(id); err != nil {
		return "", err
	}

	return "Сотрудник удалён.", nil
}

func (cli *CLI) render() {
	fmt.Fprint(cli.output, clearScreen)
	fmt.Fprintln(cli.output, "┌─────────────────────────────────┐")
	fmt.Fprintln(cli.output, "│               HRM               │")
	fmt.Fprintln(cli.output, "├─────────────────────────────────┤")
	fmt.Fprintln(cli.output, "│ 1. Добавить сотрудника          │")
	fmt.Fprintln(cli.output, "│ 2. Найти сотрудника             │")
	fmt.Fprintln(cli.output, "│ 3. Удалить сотрудника           │")
	fmt.Fprintln(cli.output, "│ 4. Показать всех сотрудников    │")
	fmt.Fprintln(cli.output, "│ 0. Выйти                        │")
	fmt.Fprintln(cli.output, "└─────────────────────────────────┘")
	fmt.Fprintln(cli.output)
	fmt.Fprintln(cli.output, cli.lastResponse)
	fmt.Fprintln(cli.output)
}

func (cli *CLI) shutdown() {
	cli.lastResponse = "До свидания!"
	cli.render()
}

type readResult struct {
	value string
	err   error
}

func (cli *CLI) readText(ctx context.Context, prompt string) (string, error) {
	fmt.Fprint(cli.output, prompt)

	result := make(chan readResult, 1)
	go func() {
		value, err := cli.input.ReadString('\n')
		result <- readResult{value: value, err: err}
	}()

	var value string
	var err error
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case read := <-result:
		value, err = read.value, read.err
	}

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

func (cli *CLI) readInt(ctx context.Context, prompt string) (int, error) {
	value, err := cli.readText(ctx, prompt)
	if err != nil {
		return 0, err
	}

	number, err := strconv.Atoi(value)
	if err != nil {
		return 0, ErrExpectedInt
	}
	return number, nil
}

func formatEmployees(employees []Employee) string {
	if len(employees) == 0 {
		return "Список сотрудников пуст."
	}

	var buffer bytes.Buffer
	table := tabwriter.NewWriter(&buffer, 0, 4, 2, ' ', 0)
	fmt.Fprintln(table, "ID\tИмя\tВозраст\tДолжность\tЗарплата")
	for _, employee := range employees {
		fmt.Fprintf(
			table,
			"%d\t%s\t%d\t%s\t%d\n",
			employee.Id,
			employee.Name,
			employee.Age,
			employee.Position,
			employee.Salary,
		)
	}
	_ = table.Flush()

	return strings.TrimRight(buffer.String(), "\n")
}

func formatError(err error) string {
	return "Ошибка: " + err.Error()
}
