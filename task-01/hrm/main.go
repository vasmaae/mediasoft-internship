package main

import (
	"os"
)

func main() {
	repo := NewRepo()
	cli := NewCLI(os.Stdin, os.Stdout, repo)
	cli.Run()
}
