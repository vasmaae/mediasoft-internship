package main

import "errors"

var (
	ErrEmployeeNotFound = errors.New("employee not found")
	ErrEmployeeExists   = errors.New("employee already exists")
	ErrRepositoryFull   = errors.New("repository is full")
	ErrInvalidEmployee  = errors.New("invalid employee")

	ErrEmptyValue    = errors.New("значение не может быть пустым")
	ErrExpectedInt   = errors.New("ожидалось целое число")
	ErrUnknownAction = errors.New("неизвестная команда")
)
