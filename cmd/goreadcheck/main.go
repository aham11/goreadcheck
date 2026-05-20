package main

import (
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/aham11/goreadcheck/internal/checker"
	"github.com/aham11/goreadcheck/internal/logging"
)

func main() {
	logger := logging.New()
	if len(os.Args) < 2 {
		logger.Fatal("usage: goreadcheck <file>")
	}

	path := os.Args[1]

	file, err := os.Open(path)
	if err != nil {
		log.Fatalf("open file: %v", err)
	}
	defer file.Close()

	err = checker.Check(file, 20, []string{"bad", "hack"})

	if err != nil {
		if errors.Is(err, checker.ErrEmptyInput) {
			logger.Fatalf("empty input")
		}

		var lineErr *checker.LineTooLongError
		if errors.As(err, &lineErr) {
			logger.Fatalf(
				"line too long line=%d max=%d got=%d",
				lineErr.Line,
				lineErr.Max,
				lineErr.Got,
			)
		}

		var wordErr *checker.ForbiddenWordError
		if errors.As(err, &wordErr) {
			logger.Fatalf(
				"forbidden word line=%d word=%q",
				wordErr.Line,
				wordErr.Word,
			)
		}

		logger.Fatalf("check failed: %v", err)
	}

	fmt.Println("input valid")
}
