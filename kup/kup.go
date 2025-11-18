package kup

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

type Options struct {
	Count      bool // -c
	Dup        bool // -d
	Uniq       bool // -u
	IgnoreCase bool // -i
	NumFields  int  // -f
	NumChars   int  // -s
}

type lineKey struct {
	text         string
	isEmptyInput bool
}

func skipFieldsAndChars(line string, opts Options) (key string, isEmptyInput bool) {
	if line == "" {
		return line, true
	}

	if opts.NumFields > 0 {
		fields := strings.Fields(line)
		if len(fields) <= opts.NumFields {
			line = ""
		} else {
			line = strings.Join(fields[opts.NumFields:], " ")
		}
	}

	if opts.NumChars > 0 && line != "" {
		runes := []rune(line)
		if len(runes) <= opts.NumChars {
			line = ""
		} else {
			line = string(runes[opts.NumChars:])
		}
	}

	if opts.IgnoreCase && line != "" {
		line = strings.ToLower(line)
	}

	return line, false
}

func CountLines(lines []string, opts Options) map[lineKey]int {
	counts := make(map[lineKey]int)
	for _, line := range lines {
		keyText, isEmptyInput := skipFieldsAndChars(line, opts)
		key := lineKey{text: keyText, isEmptyInput: isEmptyInput}
		counts[key]++
	}
	return counts
}

func WriteUniqueLines(w io.Writer, lines []string, opts Options) {
	counts := CountLines(lines, opts)
	printed := make(map[lineKey]bool)

	for _, line := range lines {
		keyText, isEmptyInput := skipFieldsAndChars(line, opts)
		key := lineKey{text: keyText, isEmptyInput: isEmptyInput}
		if printed[key] {
			continue
		}

		count := counts[key]

		if opts.Dup && count < 2 {
			continue
		}
		if opts.Uniq && count != 1 {
			continue
		}

		if opts.Count {
			fmt.Fprintf(w, "%d %s\n", count, line)
		} else {
			fmt.Fprintln(w, line)
		}

		printed[key] = true
	}
}

func ReadLines(r io.Reader) []string {
	scanner := bufio.NewScanner(r)
	var lines []string
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Ошибка чтения input: %v\n", err)
	}
	return lines
}

func ReadLinesFromFile(filename string) []string {
	file, err := os.Open(filename)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Ошибка открытия файла: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()

	return ReadLines(file)
}

func ParseFlags() Options {
	var opts Options
	flag.BoolVar(&opts.Count, "c", false, "Количество строк")
	flag.BoolVar(&opts.Dup, "d", false, "Только дубликаты")
	flag.BoolVar(&opts.Uniq, "u", false, "Только уникальные")
	flag.BoolVar(&opts.IgnoreCase, "i", false, "Игнорировать регистр")
	flag.IntVar(&opts.NumFields, "f", 0, "Игнорировать первые num_fields полей")
	flag.IntVar(&opts.NumChars, "s", 0, "Игнорировать первые num_chars символов")
	flag.Parse()
	return opts
}

func ValidateFlags(opts Options) {
	numFlags := 0
	if opts.Count {
		numFlags++
	}
	if opts.Dup {
		numFlags++
	}
	if opts.Uniq {
		numFlags++
	}
	if numFlags > 1 {
		fmt.Fprintf(os.Stderr, "Ошибка: флаги -c, -d, -u взаимоисключаемы\n")
		fmt.Fprintf(os.Stderr, "Использование: %s [-c | -d | -u] [-i] [-f num] [-s num] [input_file] [output_file]\n", os.Args[0])
		os.Exit(1)
	}
}
