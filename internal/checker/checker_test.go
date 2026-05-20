package checker

import (
	"errors"
	"strings"
	"testing"
)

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
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Check(strings.NewReader(tt.input), tt.maxLen, tt.forbidden)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Check() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func fatal(t *testing.T, err error) {
	t.Helper()
	t.Fatal(err)
}
