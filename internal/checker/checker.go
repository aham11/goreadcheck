package checker

import "fmt"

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
