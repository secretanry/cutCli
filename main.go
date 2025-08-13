package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	fieldsFlag := flag.String("f", "", "Fields to output (e.g., 1,3-5)")
	delimiterFlag := flag.String("d", "\t", "Delimiter character")
	separatedFlag := flag.Bool("s", false, "Only output lines containing delimiter")

	flag.Parse()

	if *fieldsFlag == "" {
		return fmt.Errorf("field specification (-f) is required")
	}

	fields, err := parseFields(*fieldsFlag)
	if err != nil {
		return fmt.Errorf("invalid field specification: %w", err)
	}

	return processInput(fields, *delimiterFlag, *separatedFlag)
}

func processInput(fields []int, delimiter string, separated bool) error {
	scanner := bufio.NewScanner(os.Stdin)

	for scanner.Scan() {
		line := scanner.Text()

		if separated && !strings.Contains(line, delimiter) {
			continue
		}
		parts := strings.Split(line, delimiter)

		output := make([]string, 0, len(fields))
		for _, field := range fields {
			if field > 0 && field <= len(parts) {
				output = append(output, parts[field-1])
			}
		}
		if len(output) > 0 {
			fmt.Println(strings.Join(output, delimiter))
		}
	}

	return scanner.Err()
}
