package main

import (
	"bytes"
	"flag"
	"os"
	"testing"
)

func TestMainFunctionality(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		fields    string
		delim     string
		separated bool
		expected  string
	}{
		{
			name:      "basic field selection",
			input:     "a\tb\tc\td\ne\tf\tg\th",
			fields:    "1,3",
			delim:     "\t",
			separated: false,
			expected:  "a\tc\ne\tg\n",
		},
		{
			name:      "range field selection",
			input:     "a\tb\tc\td\ne\tf\tg\th",
			fields:    "2-4",
			delim:     "\t",
			separated: false,
			expected:  "b\tc\td\nf\tg\th\n",
		},
		{
			name:      "mixed fields and ranges",
			input:     "a\tb\tc\td\ne\tf\tg\th",
			fields:    "1,3-4,6",
			delim:     "\t",
			separated: false,
			expected:  "a\tc\td\ne\tg\th\n",
		},
		{
			name:      "custom delimiter",
			input:     "a,b,c,d\ne,f,g,h",
			fields:    "1,3",
			delim:     ",",
			separated: false,
			expected:  "a,c\ne,g\n",
		},
		{
			name:      "separated flag - lines with delimiter",
			input:     "a\tb\tc\nno-delimiter\nd\te\tf",
			fields:    "1,3",
			delim:     "\t",
			separated: true,
			expected:  "a\tc\nd\tf\n",
		},
		{
			name:      "separated flag - lines without delimiter ignored",
			input:     "a\tb\tc\nno-delimiter\nd\te\tf",
			fields:    "1,3",
			delim:     "\t",
			separated: false,
			expected:  "a\tc\nno-delimiter\nd\tf\n",
		},
		{
			name:      "fields out of bounds",
			input:     "a\tb\tc",
			fields:    "1,5,7",
			delim:     "\t",
			separated: false,
			expected:  "a\n",
		},
		{
			name:      "empty fields ignored",
			input:     "a\tb\tc",
			fields:    "1,0,3",
			delim:     "\t",
			separated: false,
			expected:  "a\tc\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpFile, err := os.CreateTemp("", "cut_test_*")
			if err != nil {
				t.Fatalf("Failed to create temp file: %v", err)
			}
			defer os.Remove(tmpFile.Name())

			if _, err := tmpFile.WriteString(tt.input); err != nil {
				t.Fatalf("Failed to write to temp file: %v", err)
			}
			tmpFile.Close()

			oldStdin := os.Stdin
			file, err := os.Open(tmpFile.Name())
			if err != nil {
				t.Fatalf("Failed to open temp file: %v", err)
			}
			os.Stdin = file
			defer func() {
				file.Close()
				os.Stdin = oldStdin
			}()

			oldStdout := os.Stdout
			r, w, err := os.Pipe()
			if err != nil {
				t.Fatalf("Failed to create pipe: %v", err)
			}
			os.Stdout = w
			defer func() {
				os.Stdout = oldStdout
			}()

			os.Args = []string{"cutCli", "-f", tt.fields, "-d", tt.delim}
			if tt.separated {
				os.Args = append(os.Args, "-s")
			}

			flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ExitOnError)

			err = run()
			if err != nil {
				t.Fatalf("Program failed: %v", err)
			}

			w.Close()
			var buf bytes.Buffer
			_, err = buf.ReadFrom(r)
			if err != nil {
				t.Fatalf("Failed to read output: %v", err)
			}

			output := buf.String()
			if output != tt.expected {
				t.Errorf("Expected output:\n%q\nGot output:\n%q", tt.expected, output)
			}
		})
	}
}

func TestErrorHandling(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		wantErr bool
	}{
		{
			name:    "missing fields flag",
			args:    []string{"cutCli"},
			wantErr: true,
		},
		{
			name:    "empty fields flag",
			args:    []string{"cutCli", "-f", ""},
			wantErr: true,
		},
		{
			name:    "invalid field specification",
			args:    []string{"cutCli", "-f", "1,a,3"},
			wantErr: true,
		},
		{
			name:    "invalid range",
			args:    []string{"cutCli", "-f", "1-"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			oldStdin := os.Stdin
			r, w, err := os.Pipe()
			if err != nil {
				t.Fatalf("Failed to create pipe: %v", err)
			}
			os.Stdin = r
			defer func() {
				r.Close()
				os.Stdin = oldStdin
			}()

			os.Args = tt.args

			flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ExitOnError)

			w.Close()

			err = run()
			if (err != nil) != tt.wantErr {
				t.Errorf("Expected error: %v, got: %v", tt.wantErr, err)
			}
		})
	}
}
