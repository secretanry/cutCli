package main

import (
	"reflect"
	"testing"
)

func TestParseFields(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    []int
		wantErr bool
	}{
		{
			name:    "single field",
			input:   "1",
			want:    []int{1},
			wantErr: false,
		},
		{
			name:    "multiple fields",
			input:   "1,3,5",
			want:    []int{1, 3, 5},
			wantErr: false,
		},
		{
			name:    "range fields",
			input:   "1-3",
			want:    []int{1, 2, 3},
			wantErr: false,
		},
		{
			name:    "mixed fields and ranges",
			input:   "1,3-5,7",
			want:    []int{1, 3, 4, 5, 7},
			wantErr: false,
		},
		{
			name:    "fields with spaces",
			input:   " 1 , 3 - 5 , 7 ",
			want:    []int{1, 3, 4, 5, 7},
			wantErr: false,
		},
		{
			name:    "empty input",
			input:   "",
			want:    nil,
			wantErr: true,
		},
		{
			name:    "only spaces",
			input:   "   ",
			want:    nil,
			wantErr: true,
		},
		{
			name:    "invalid field number",
			input:   "1,a,3",
			want:    nil,
			wantErr: true,
		},
		{
			name:    "zero field number",
			input:   "0,1,2",
			want:    []int{1, 2},
			wantErr: false,
		},
		{
			name:    "negative field number",
			input:   "-1,1,2",
			want:    []int{1, 2},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseFields(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("parseFields() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("parseFields() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseRange(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    []int
		wantErr bool
	}{
		{
			name:    "simple range",
			input:   "1-3",
			want:    []int{1, 2, 3},
			wantErr: false,
		},
		{
			name:    "single number range",
			input:   "5-5",
			want:    []int{5},
			wantErr: false,
		},
		{
			name:    "large range",
			input:   "10-12",
			want:    []int{10, 11, 12},
			wantErr: false,
		},
		{
			name:    "invalid format - no dash",
			input:   "123",
			want:    nil,
			wantErr: true,
		},
		{
			name:    "invalid format - multiple dashes",
			input:   "1-2-3",
			want:    nil,
			wantErr: true,
		},
		{
			name:    "invalid format - dash only",
			input:   "-",
			want:    nil,
			wantErr: true,
		},
		{
			name:    "invalid format - start empty",
			input:   "-3",
			want:    nil,
			wantErr: true,
		},
		{
			name:    "invalid format - end empty",
			input:   "1-",
			want:    nil,
			wantErr: true,
		},
		{
			name:    "invalid format - both empty",
			input:   "-",
			want:    nil,
			wantErr: true,
		},
		{
			name:    "start greater than end",
			input:   "5-3",
			want:    []int{},
			wantErr: false,
		},
		{
			name:    "zero start",
			input:   "0-3",
			want:    []int{},
			wantErr: false,
		},
		{
			name:    "zero end",
			input:   "1-0",
			want:    []int{},
			wantErr: false,
		},
		{
			name:    "negative start",
			input:   "-1-3",
			want:    nil,
			wantErr: true,
		},
		{
			name:    "negative end",
			input:   "1--3",
			want:    nil,
			wantErr: true,
		},
		{
			name:    "non-numeric start",
			input:   "a-3",
			want:    nil,
			wantErr: true,
		},
		{
			name:    "non-numeric end",
			input:   "1-b",
			want:    nil,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseRange(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("parseRange() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("parseRange() = %v, want %v", got, tt.want)
			}
		})
	}
}
