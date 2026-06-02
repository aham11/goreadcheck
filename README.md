# goreadcheck

A small Go CLI used to validate text input while practicing core Effective Go concepts such as io.Reader, custom errors, error wrapping, errors.Is, errors.As, unit testing, and integration testing.

## Features

- Validate text input line by line using bufio.Scanner
- Detect empty input
- Detect lines that exceed a maximum length
- Detect forbidden words
- Use sentinel errors and custom typed errors
- Wrap errors using fmt.Errorf("%w")
- Support large input lines by configuring scanner.Buffer
- Use a dedicated logging package
- Include unit tests and CLI integration tests

## Concepts Practiced

### Input Processing
- io.Reader
- bufio.Scanner
- scanner.Buffer
- line-by-line validation

### Error Handling
- Sentinel errors
- Custom error types
- errors.Is
- errors.As
- Error wrapping with %w

### Testing
- Table-driven tests
- t.Run
- t.Helper
- Custom test helpers
- Regression tests
- Integration tests with os/exec

### CLI Development
- File handling
- defer file.Close()
- Standard output and standard error
- Dedicated logger package

## Project Structure

```text
goreadcheck/
├── cmd
│   └── goreadcheck
│       ├── main.go
│       └── main_test.go
├── internal
│   ├── checker
│   │   ├── checker.go
│   │   └── checker_test.go
│   └── logging
│       └── logger.go
├── go.mod
├── .gitignore
└── README.md
```
## Usage

Validate a file:

```bash
go run ./cmd/goreadcheck input.txt
```
Example:

```bash
echo "hello world" > input.txt
go run ./cmd/goreadcheck input.txt
```
Output:

```text
input valid
```
Example with a forbidden word:

```bash
echo "this is bad" > input.txt
go run ./cmd/goreadcheck input.txt
```
Output:

```text
goreadcheck: forbidden word line=1 word="bad"
```
## Running Tests

Run all tests:

```bash
go test ./...
```
Run tests with verbose output:

```bash
go test ./... -v
```
## Large Input Handling

While developing the project, a limitation of bufio.Scanner was investigated and documented through tests. By default, Scanner refuses tokens larger than its internal limit.

The project now configures a larger buffer using:

```go
scanner.Buffer(make([]byte, 1024), 1024*1024)
```
This allows the validator to process larger input lines while preserving the simplicity of the Scanner API.

## Learning Outcomes

This project was built to practice:

- Thinking in terms of interfaces (io.Reader)
- Understanding the difference between sentinel and typed errors
- Using errors.Is and errors.As
- Investigating limitations of standard library components
- Writing regression tests before applying fixes
- Building and testing a real CLI application
- Structuring Go projects using cmd and internal packages
