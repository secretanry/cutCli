# cutCli - Go Implementation of cut Utility

## Features

- **Field Selection**: Extract specific fields using the `-f` flag
- **Range Support**: Support for field ranges (e.g., `3-5`)
- **Custom Delimiters**: Use any character as delimiter with `-d` flag
- **Separated Lines Only**: Option to process only lines containing the delimiter with `-s` flag
- **Efficient Processing**: Optimized for handling large files

## Installation

```bash
# Clone the repository
git clone https://github.com/secretanry/cutCli.git
cd cutCli

# Build the binary
make build

# Install (optional)
make install
```

## Usage

```bash
# Basic usage - extract fields 1 and 3
echo -e "a\tb\tc\td" | ./cutCli -f "1,3"

# Extract range of fields
echo -e "a\tb\tc\td\te" | ./cutCli -f "2-4"

# Use custom delimiter
echo -e "a,b,c,d" | ./cutCli -f "1,3" -d ","

# Only process lines containing delimiter
echo -e "a\tb\tc\nno-delimiter\nd\te\tf" | ./cutCli -f "1,3" -s

# Mixed fields and ranges
echo -e "a\tb\tc\td\te\tf" | ./cutCli -f "1,3-4,6"
```

## Command Line Flags

- `-f "fields"` - **Required**. Specify fields to output. Supports:
  - Single fields: `1`, `3`, `5`
  - Ranges: `1-3`, `5-7`
  - Mixed: `1,3-5,7`
- `-d "delimiter"` - Delimiter character (default: tab `\t`)
- `-s` - Only output lines containing the delimiter

## Field Specification Examples

| Specification | Description | Fields Selected |
|---------------|-------------|-----------------|
| `1` | Single field | Field 1 |
| `1,3,5` | Multiple fields | Fields 1, 3, 5 |
| `1-3` | Range | Fields 1, 2, 3 |
| `1,3-5,7` | Mixed | Fields 1, 3, 4, 5, 7 |
| `2-4,6,8-10` | Complex mixed | Fields 2, 3, 4, 6, 8, 9, 10 |

## Examples

### Example 1: Basic Field Extraction
```bash
$ echo -e "apple\tbanana\tcherry\tdate" | ./cutCli -f "1,3"
apple	cherry
```

### Example 2: Range Extraction
```bash
$ echo -e "red\tgreen\tblue\tyellow\tpurple" | ./cutCli -f "2-4"
green	blue	yellow
```

### Example 3: Custom Delimiter
```bash
$ echo -e "John,Doe,30,Engineer" | ./cutCli -f "1,4" -d ","
John	Engineer
```

### Example 4: Separated Lines Only
```bash
$ echo -e "a\tb\tc\nno-delimiter\nd\te\tf" | ./cutCli -f "1,3" -s
a	c
d	f
```

### Example 5: Processing File
```bash
$ cat data.txt | ./cutCli -f "1,3-5" -d "|"
```

## Error Handling

The utility provides clear error messages for:
- Missing required `-f` flag
- Invalid field specifications
- Invalid range formats
- Non-numeric field values
- Negative or zero field numbers

## Testing

Run the test suite:

```bash
# Run all tests
make test

# Run tests with coverage
make test-coverage
```

## Performance

The implementation is optimized for:
- **Memory Efficiency**: Uses buffered I/O for large files
- **CPU Efficiency**: Minimal string operations per line

## Requirements

- Go 1.24 or later
- Unix-like operating system

## License

This project is open source and available under the MIT License.
