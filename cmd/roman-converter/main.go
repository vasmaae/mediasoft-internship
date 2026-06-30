package main

import (
	"fmt"
	"os"

	"github.com/vasmaae/mediasoft-internship/internal/roman"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: roman-converter <roman numeral> [roman numeral...]")
		os.Exit(1)
	}

	for _, arg := range os.Args[1:] {
		value, err := roman.ToArabic(arg)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", arg, err)
			os.Exit(1)
		}

		fmt.Printf("%s = %d\n", arg, value)
	}
}
