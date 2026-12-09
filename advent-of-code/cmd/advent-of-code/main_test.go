package main

import (
	"fmt"
	"io"
	"os"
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

func TestMain(t *testing.T) {
	t.Run("test_when_executed_then_prints_year", func(t *testing.T) {
		// Arrange
		expectedYear := 2024
		expectedText := fmt.Sprintf("Executing year=%d\n", expectedYear)

		// Act
		actualText := captureOutput(t, main)

		// Assert
		if actualText != expectedText {
			t.Errorf("actualText=%q, expectedText=%q", actualText, expectedText)
		}
	})
}
