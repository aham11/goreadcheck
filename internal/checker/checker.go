package checker

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

var ErrEmptyInput = fmt.Errorf("empty input")

type LineTooLongError struct {
	Line int
	Max  int
	Got  int
}

func (e *LineTooLongError) Error() string {
	return fmt.Sprintf("line%d too long: max=%d got=%d", e.Line, e.Max, e.Got)
}

type ForbiddenWordError struct {
	Line int
	Word string
}

func (e *ForbiddenWordError) Error() string {
	return fmt.Sprintf("line %d contains forbidden word %q", e.Line, e.Word)
}

func Check(r io.Reader, maxLineLen int, forbidden []string) error {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 1024), 1024*1024)
	lineNumber := 0
	for scanner.Scan() {
		lineNumber++
		line := scanner.Text()
		if len(line) > maxLineLen {
			return &LineTooLongError{
				Line: lineNumber,
				Max:  maxLineLen,
				Got:  len(line),
			}
		}
		for _, word := range forbidden {
			if strings.Contains(line, word) {
				return &ForbiddenWordError{
					Line: lineNumber,
					Word: word,
				}
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("scan input: %w", err)
	}
	if lineNumber == 0 {
		return ErrEmptyInput
	}
	return nil
}
