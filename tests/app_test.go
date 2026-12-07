package tests

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/as1ndyx/config-translator/src/app"
)

// testFileMode задаёт права временных файлов тестов.
const testFileMode = 0600

// TestRunSuccess проверяет замену файла результатом и отсутствие диагностики.
func TestRunSuccess(t *testing.T) {
	path := filepath.Join(t.TempDir(), "result.json")
	if err := os.WriteFile(path, []byte("old"), testFileMode); err != nil {
		t.Fatal(err)
	}
	var diagnostics strings.Builder
	code := app.Run([]string{"-output", path}, strings.NewReader("{a=1.}"), &diagnostics)
	data, err := os.ReadFile(path)
	if code != app.ExitOK || err != nil || diagnostics.String() != "" {
		t.Fatalf("код %d, ошибка %v, stderr %s", code, err, &diagnostics)
	}
	if string(data) != "{\n  \"a\": 1.0\n}\n" {
		t.Fatalf("неверный JSON: %s", data)
	}
}

// TestRunFlags проверяет обязательный путь, справку и ошибочные аргументы.
func TestRunFlags(t *testing.T) {
	cases := []struct {
		args []string
		code int
	}{
		{nil, app.ExitError}, {[]string{"-output"}, app.ExitError},
		{[]string{"-output", " "}, app.ExitError}, {[]string{"-bad"}, app.ExitError},
		{[]string{"-output", "a", "extra"}, app.ExitError},
		{[]string{"-help"}, app.ExitOK}, {[]string{"-h"}, app.ExitOK},
	}
	for _, tc := range cases {
		t.Run(strings.Join(tc.args, " "), func(t *testing.T) {
			var diagnostics strings.Builder
			code := app.Run(tc.args, strings.NewReader("{}"), &diagnostics)
			if code != tc.code || diagnostics.String() == "" {
				t.Fatalf("код %d, stderr %s", code, &diagnostics)
			}
		})
	}
}

// TestInvalidInputPreservesFile проверяет сохранность предыдущего результата.
func TestInvalidInputPreservesFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "result.json")
	if err := os.WriteFile(path, []byte("old"), testFileMode); err != nil {
		t.Fatal(err)
	}
	var diagnostics strings.Builder
	code := app.Run([]string{"-output", path}, strings.NewReader("{a=1}"), &diagnostics)
	data, err := os.ReadFile(path)
	if code != app.ExitError || err != nil || string(data) != "old" {
		t.Fatalf("код %d, ошибка %v, файл %q", code, err, data)
	}
}

// TestOutputErrors проверяет отсутствующий каталог и каталог вместо файла.
func TestOutputErrors(t *testing.T) {
	directory := t.TempDir()
	paths := []string{filepath.Join(directory, "missing", "out.json"), directory}
	for _, path := range paths {
		var diagnostics strings.Builder
		code := app.Run([]string{"-output", path}, strings.NewReader("{}"), &diagnostics)
		if code != app.ExitError || !strings.Contains(diagnostics.String(), "ошибка:") {
			t.Fatalf("код %d, stderr %s", code, &diagnostics)
		}
	}
	entries, err := os.ReadDir(directory)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		t.Errorf("остался временный файл %s", entry.Name())
	}
}

// brokenReader моделирует отказ стандартного ввода.
type brokenReader struct{}

// Read возвращает ошибку чтения вместо содержимого.
func (brokenReader) Read(data []byte) (int, error) {
	return 0, fmt.Errorf("input unavailable")
}

// TestReadError проверяет отказ ввода без создания выходного файла.
func TestReadError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out.json")
	var diagnostics strings.Builder
	code := app.Run([]string{"-output", path}, brokenReader{}, &diagnostics)
	if code != app.ExitError || !strings.Contains(diagnostics.String(), "input unavailable") {
		t.Fatalf("код %d, stderr %s", code, &diagnostics)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("файл создан: %v", err)
	}
}
