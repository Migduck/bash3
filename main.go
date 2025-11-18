package main

import (
	"flag"
	"fmt"
	"os"

	"my_hw1/kup"
)

func main() {

	opts := kup.ParseFlags()
	args := flag.Args()

	var inputFile string
	var outputFile string

	if len(args) >= 1 {
		inputFile = args[0]
	}
	if len(args) >= 2 {
		outputFile = args[1]
	}

	kup.ValidateFlags(opts)

	// Чтение
	var lines []string
	if inputFile != "" {
		lines = kup.ReadLinesFromFile(inputFile)
	} else {
		lines = kup.ReadLines(os.Stdin)
	}

	// Вывод
	var output *os.File
	var err error
	if outputFile != "" {
		output, err = os.Create(outputFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Ошибка создания output file: %v\n", err)
			os.Exit(1)
		}
		defer output.Close()
	} else {
		output = os.Stdout
	}

	kup.WriteUniqueLines(output, lines, opts)
}
