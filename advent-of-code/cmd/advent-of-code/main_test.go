package main

import (
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
)

func captureOutput(t *testing.T, fn func()) string {
	t.Helper()

	oldStdout := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}

	os.Stdout = w
	defer func() {
		os.Stdout = oldStdout
		_ = w.Close()
		_ = r.Close()
	}()

	fn()

	os.Stdout = oldStdout
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}

	output, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}

	return string(output)
}

func TestParseArgs(t *testing.T) {
	t.Run("test_when_year_day_and_input_passed_then_returns_them", func(t *testing.T) {
		// Arrange
		expectedYear := 2025
		expectedDay := 10
		expectedInput := "Dev/sample.txt"
		args := []string{fmt.Sprintf("-year=%d", expectedYear), fmt.Sprintf("-day=%d", expectedDay), fmt.Sprintf("-input=%s", expectedInput)}

		// Act
		actualYear, actualDay, actualInput, err := parseArgs(args)

		// Assert
		if err != nil {
			t.Fatalf("Got an expected error: expectedErr=%q", err)
		}
		if actualYear != expectedYear {
			t.Fatalf("actualYear=%d, expectedYear=%d", actualYear, expectedYear)
		}
		if actualDay != expectedDay {
			t.Fatalf("actualDay=%d, expectedDay=%d", actualDay, expectedDay)
		}
		if actualInput != expectedInput {
			t.Fatalf("actualInput=%s, expectedInput=%s", actualInput, expectedInput)
		}
	})

	t.Run("test_when_str_passed_then_errors", func(t *testing.T) {
		// Arrange
		invalidYear := "2025"

		expectedYear := 0
		expectedErrorMessage := "invalid value"

		args := []string{fmt.Sprintf("-year=%q", invalidYear)}

		// Act
		actualYear, _, _, err := parseArgs(args)
		actualErrorMessage := err.Error()

		// Assert
		if !strings.Contains(actualErrorMessage, expectedErrorMessage) {
			t.Fatalf("\nexpected=\n%#v\nactual=\n%#v\n", expectedErrorMessage, actualErrorMessage)
		}
		if actualYear != expectedYear {
			t.Fatalf("\nexpected=\n%#v\nactual=\n%#v\n", expectedYear, actualYear)
		}
	})
}

func TestMain(t *testing.T) {
	t.Run("test_when_year_is_2024_then_prints_year", func(t *testing.T) {
		// Arrange
		expectedYear := 2024
		expectedText := fmt.Sprintf("Executing year=%d\n", expectedYear)

		initalArgs := os.Args
		defer func() { os.Args = initalArgs }()
		os.Args = []string{initalArgs[0], fmt.Sprintf("-year=%d", expectedYear)}

		// Act
		actualText := captureOutput(t, main)

		// Assert
		if actualText != expectedText {
			t.Fatalf("actualText=%q, expectedText=%q", actualText, expectedText)
		}
	})

	t.Run("test_when_year_is_2026_then_prints_year", func(t *testing.T) {
		// Arrange
		expectedYear := 2026
		expectedText := fmt.Sprintf("Executing year=%d\n", expectedYear)

		initalArgs := os.Args
		defer func() { os.Args = initalArgs }()
		os.Args = []string{initalArgs[0], fmt.Sprintf("-year=%d", expectedYear)}

		// Act
		actualText := captureOutput(t, main)

		// Assert
		if actualText != expectedText {
			t.Fatalf("actualText=%q, expectedText=%q", actualText, expectedText)
		}
	})

	t.Run("test_when_year_is_invalid_then_prints_error", func(t *testing.T) {
		// Arrange
		expectedYear := "advent"
		expectedErrorMessage := "invalid value"
		unexpectedErrorMessage := "Executing year"

		initalArgs := os.Args
		defer func() { os.Args = initalArgs }()
		os.Args = []string{initalArgs[0], fmt.Sprintf("-year=%s", expectedYear)}

		// Act
		actualErrorMessage := captureOutput(t, main)

		// Assert
		if !strings.Contains(actualErrorMessage, expectedErrorMessage) {
			t.Fatalf("actual=%q, expected=%q", actualErrorMessage, expectedErrorMessage)
		}
		if strings.Contains(actualErrorMessage, unexpectedErrorMessage) {
			t.Fatalf("Saw `%s` unexpectedly!", unexpectedErrorMessage)
		}
	})
}
