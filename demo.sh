#!/bin/bash

echo "=== cutCli Demo Script ==="
echo "Building the utility..."
make build

if [ ! -f "./cutCli" ]; then
    echo "Error: Failed to build the utility"
    exit 1
fi

echo -e "\n=== Basic Field Selection ==="
echo "Input: apple\tbanana\tcherry\tdate"
echo "Command: ./cutCli -f \"1,3\""
echo -e "apple\tbanana\tcherry\tdate" | ./cutCli -f "1,3"

echo -e "\n=== Range Field Selection ==="
echo "Input: red\tgreen\tblue\tyellow\tpurple\torange"
echo "Command: ./cutCli -f \"2-4\""
echo -e "red\tgreen\tblue\tyellow\tpurple\torange" | ./cutCli -f "2-4"

echo -e "\n=== Custom Delimiter (CSV) ==="
echo "Input: John,Doe,30,Engineer,New York"
echo "Command: ./cutCli -f \"1,4\" -d \",\""
echo -e "John,Doe,30,Engineer,New York" | ./cutCli -f "1,4" -d ","

echo -e "\n=== Mixed Fields and Ranges ==="
echo "Input: 1\t2\t3\t4\t5\t6\t7\t8\t9\t10"
echo "Command: ./cutCli -f \"1,3-5,7\""
echo -e "1\t2\t3\t4\t5\t6\t7\t8\t9\t10" | ./cutCli -f "1,3-5,7"

echo -e "\n=== Separated Flag (lines with delimiter only) ==="
echo "Input:"
echo "a\tb\tc"
echo "no-delimiter"
echo "d\te\tf"
echo "Command: ./cutCli -f \"1,3\" -s"
echo -e "a\tb\tc\nno-delimiter\nd\te\tf" | ./cutCli -f "1,3" -s

echo -e "\n=== Processing Sample Data File ==="
echo "Command: cat sample_data.txt | ./cutCli -f \"1,3,5\""
cat sample_data.txt | ./cutCli -f "1,3,5"

echo -e "\n=== Processing CSV File ==="
echo "Command: cat sample_data.csv | ./cutCli -f \"2-4\" -d \",\""
cat sample_data.csv | ./cutCli -f "2-4" -d ","

echo -e "\n=== Complex Field Selection ==="
echo "Input: alpha\tbeta\tgamma\tdelta\tepsilon\tzeta"
echo "Command: ./cutCli -f \"1,3-4,6\""
echo -e "alpha\tbeta\tgamma\tdelta\tepsilon\tzeta" | ./cutCli -f "1,3-4,6"

echo -e "\n=== Error Handling Examples ==="
echo "1. Missing fields flag:"
./cutCli 2>/dev/null || echo "Error caught: Missing -f flag"

echo -e "\n2. Invalid field specification:"
echo "test" | ./cutCli -f "1,a,3" 2>/dev/null || echo "Error caught: Invalid field 'a'"

echo -e "\n3. Invalid range:"
echo "test" | ./cutCli -f "1-" 2>/dev/null || echo "Error caught: Invalid range '1-'"

echo -e "\n=== Performance Test ==="
echo "Generating large test data (10000 lines)..."
for i in {1..10000}; do
    echo -e "line${i}\tfield1\tfield2\tfield3\tfield4\tfield5"
done > large_test.txt

echo "Processing large file with fields 1,3,5..."
time cat large_test.txt | ./cutCli -f "1,3,5" > /dev/null

echo "Cleaning up..."
rm -f large_test.txt

echo -e "\n=== Demo Complete ==="
