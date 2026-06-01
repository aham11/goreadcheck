package checker

import (
	"errors"
	"strings"
	"testing"
)

type brokenReader struct{}

func (b brokenReader) Read(p []byte) (int, error) {
	return 0, errors.New("boom")
}
func TestCheck(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		maxLen    int
		forbidden []string
		wantErr   error
	}{
		{
			name:      "valid input",
			input:     "hello\nworld",
			maxLen:    10,
			forbidden: []string{"bad"},
			wantErr:   nil,
		},
		{
			name:      "empty input",
			input:     "",
			maxLen:    10,
			forbidden: []string{"bad"},
			wantErr:   ErrEmptyInput,
		},
		{
			name:      "line too long",
			input:     "hello\nthis-line-is-too-long",
			maxLen:    10,
			forbidden: []string{"bad"},
			wantErr:   &LineTooLongError{},
		},
		{
			name:      "forbidden word",
			input:     "hello\nthis line is bad",
			maxLen:    50,
			forbidden: []string{"bad"},
			wantErr:   &ForbiddenWordError{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Check(strings.NewReader(tt.input), tt.maxLen, tt.forbidden)

			if tt.wantErr == nil {
				if err != nil {
					fatal(t, "Check() error = %v, want nil", err)
				}
				return
			}

			if !errors.Is(err, tt.wantErr) {
				switch tt.wantErr.(type) {
				case *LineTooLongError:
					var lineErr *LineTooLongError
					if !errors.As(err, &lineErr) {
						fatal(t, "Check() error = %v, want LineTooLongError", err)
					}
				case *ForbiddenWordError:
					var wordErr *ForbiddenWordError
					if !errors.As(err, &wordErr) {
						fatal(t, "Check() error = %v, want ForbiddenWordError", err)
					}
				default:
					fatal(t, "Check() error = %v, want %v", err, tt.wantErr)
				}
			}
		})
	}
}

func TestCheckWrappedError(t *testing.T) {
	err := Check(brokenReader{}, 10, nil)

	if err == nil {
		fatal(t, "expected wrapped error, got nil")
	}

	if !strings.Contains(err.Error(), "scan input") {
		fatal(t, "expected wrapped scan input error, got %v", err)
	}
}

/*
	func TestCheckLargeInputScannerLimit(t *testing.T) {
		input := strings.Repeat("a", 70*1024)
		err := Check(strings.NewReader(input), 100*1024, nil)
		if err == nil {
			fatal(t, "expected scanner error,got nil")
		}
		if !strings.Contains(err.Error(), "token too long") {
			fatal(t, "expected token too long error, got %v", err)
		}
	}
*/
func TestCheckLargeInput(t *testing.T) {
	input := strings.Repeat("a", 70*1024)
	err := Check(strings.NewReader(input), 100*1024, nil)
	if err != nil {
		fatal(t, "Check() error = %v, want nil", err)
	}
}
func fatal(t *testing.T, format string, args ...any) {
	t.Helper()
	t.Fatalf(format, args...)
}
