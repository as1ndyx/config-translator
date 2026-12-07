package tests

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/as1ndyx/config-translator/src/app"
)

// TestRunConstants проверяет подстановку через CLI в путь с пробелами.
func TestRunConstants(t *testing.T) {
	path := filepath.Join(t.TempDir(), "constant result.json")
	var diagnostics strings.Builder
	input := "var port=8080.; var settings={port=?(port)}; ?(settings)"
	code := app.Run([]string{"-output", path}, strings.NewReader(input), &diagnostics)
	data, err := os.ReadFile(path)
	if code != app.ExitOK || err != nil || diagnostics.String() != "" {
		t.Fatalf("код %d, ошибка %v, stderr %s", code, err, &diagnostics)
	}
	if string(data) != "{\n  \"port\": 8080.0\n}\n" {
		t.Fatalf("неверный JSON: %s", data)
	}
}

// TestConstantErrorsPreserveFile проверяет отказ CLI без повреждения результата.
func TestConstantErrorsPreserveFile(t *testing.T) {
	inputs := []string{
		"?(missing)", "var a=1.; var a=2.; ?(a)",
		"var a=?(a); ?(a)", "var a=1. ?(a)",
	}
	for _, input := range inputs {
		t.Run(input, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "result.json")
			if err := os.WriteFile(path, []byte("old"), testFileMode); err != nil {
				t.Fatal(err)
			}
			var diagnostics strings.Builder
			code := app.Run([]string{"-output", path}, strings.NewReader(input), &diagnostics)
			data, err := os.ReadFile(path)
			if code != app.ExitError || err != nil || string(data) != "old" {
				t.Fatalf("код %d, ошибка %v, результат %q", code, err, data)
			}
			if !strings.Contains(diagnostics.String(), "ошибка:") {
				t.Fatal("нет диагностики")
			}
		})
	}
}
