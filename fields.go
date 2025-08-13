package main

import (
	"fmt"
	"strconv"
	"strings"
)

// parseFields parses field specification string like "1,3-5" into slice of field numbers
func parseFields(fieldsSpec string) ([]int, error) {
	if fieldsSpec == "" {
		return nil, fmt.Errorf("empty field specification")
	}

	var fields []int
	parts := strings.Split(fieldsSpec, ",")

	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		if strings.Contains(part, "-") {
			rangeFields, err := parseRange(part)
			if err == nil && len(rangeFields) > 0 {
				fields = append(fields, rangeFields...)
			}
		} else {
			fieldNum, err := strconv.Atoi(part)
			if err != nil {
				return nil, fmt.Errorf("invalid field number '%s': %w", part, err)
			}
			if fieldNum > 0 {
				fields = append(fields, fieldNum)
			}
		}
	}

	if len(fields) == 0 {
		return nil, fmt.Errorf("no valid fields specified")
	}

	return fields, nil
}

// parseRange parses a range specification like "3-5" into slice of field numbers
func parseRange(rangeSpec string) ([]int, error) {
	parts := strings.Split(rangeSpec, "-")
	if len(parts) != 2 {
		return nil, fmt.Errorf("invalid range format, expected 'start-end'")
	}

	startStr := strings.TrimSpace(parts[0])
	endStr := strings.TrimSpace(parts[1])

	if startStr == "" || endStr == "" {
		return nil, fmt.Errorf("start and end values cannot be empty")
	}

	start, err := strconv.Atoi(startStr)
	if err != nil {
		return nil, fmt.Errorf("invalid start value '%s': %w", startStr, err)
	}

	end, err := strconv.Atoi(endStr)
	if err != nil {
		return nil, fmt.Errorf("invalid end value '%s': %w", endStr, err)
	}

	if start <= 0 || end <= 0 || start > end {
		return []int{}, nil
	}

	var fields []int
	for i := start; i <= end; i++ {
		fields = append(fields, i)
	}

	return fields, nil
}
