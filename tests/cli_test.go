package tests

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/as1ndyx/config-translator/src/app"
)

// TestCLI проверяет собранную программу через реальные stdin, stdout и stderr.
// Этап 3: эталонный JSON, коды завершения и запуск из постороннего каталога.
func TestCLI(t *testing.T) {
	binary := buildCLI(t)
	t.Run("examples", func(t *testing.T) { checkCLIExamples(t, binary) })
	t.Run("errors", func(t *testing.T) { checkCLIErrors(t, binary) })
	t.Run("flags", func(t *testing.T) { checkCLIFlags(t, binary) })
	t.Run("output", func(t *testing.T) { checkCLIOutputError(t, binary) })
}

// buildCLI собирает реальную точку входа во временный каталог теста.
func buildCLI(t *testing.T) string {
	t.Helper()
	binary := filepath.Join(t.TempDir(), "config-translator.exe")
	command := exec.Command("go", "build", "-o", binary, "./src")
	command.Dir = ".."
	if data, err := command.CombinedOutput(); err != nil {
		t.Fatalf("сборка: %v\n%s", err, data)
	}
	return binary
}

// runCLI запускает бинарный файл с заданным вводом из указанного каталога.
func runCLI(t *testing.T, binary, directory, input string, args []string) (int, string, string) {
	t.Helper()
	command := exec.Command(binary, args...)
	command.Dir = directory
	command.Stdin = strings.NewReader(input)
	var stdout, stderr strings.Builder
	command.Stdout, command.Stderr = &stdout, &stderr
	err := command.Run()
	if err != nil {
		if _, ok := err.(*exec.ExitError); !ok {
			t.Fatal(err)
		}
	}
	return command.ProcessState.ExitCode(), stdout.String(), stderr.String()
}

// readText читает проверенный тестовый файл без молчаливого пропуска ошибок.
func readText(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// checkCLIExamples сравнивает обе версии трёх примеров с независимыми эталонами.
func checkCLIExamples(t *testing.T, binary string) {
	for _, name := range []string{"server", "sensor", "game"} {
		for _, stage := range []string{"", "stage2"} {
			t.Run(filepath.Join(stage, name), func(t *testing.T) {
				input := readText(t, filepath.Join("..", "examples", stage, name+".conf"))
				want := readText(t, filepath.Join("testdata", name+".json"))
				directory := t.TempDir()
				args := []string{"-output", "result with spaces.json"}
				code, stdout, stderr := runCLI(t, binary, directory, input, args)
				if code != app.ExitOK || stdout != "" || stderr != "" {
					t.Fatalf("код %d, stdout %q, stderr %q", code, stdout, stderr)
				}
				got := readText(t, filepath.Join(directory, "result with spaces.json"))
				if got != want {
					t.Fatalf("получено %s; ожидается %s", got, want)
				}
			})
		}
	}
}

// checkCLIErrors проверяет каждый ошибочный пример и сохранность старого файла.
func checkCLIErrors(t *testing.T, binary string) {
	paths, err := filepath.Glob("../examples/stage2/errors/*.conf")
	if err != nil {
		t.Fatal(err)
	}
	if paths == nil {
		t.Fatal("не найдены ошибочные примеры")
	}
	for _, path := range paths {
		t.Run(filepath.Base(path), func(t *testing.T) {
			directory := t.TempDir()
			target := filepath.Join(directory, "result.json")
			original := "{\"preserved\":true}\n"
			if err := os.WriteFile(target, []byte(original), testFileMode); err != nil {
				t.Fatal(err)
			}
			input := readText(t, path)
			code, stdout, stderr := runCLI(t, binary, directory, input, []string{"-output", target})
			if code != app.ExitError || stdout != "" || !strings.Contains(stderr, "ошибка:") {
				t.Fatalf("код %d, stdout %q, stderr %q", code, stdout, stderr)
			}
			if got := readText(t, target); got != original {
				t.Fatalf("файл повреждён: %s", got)
			}
		})
	}
}

// checkCLIFlags проверяет реальные коды процесса для справки и неверных флагов.
func checkCLIFlags(t *testing.T, binary string) {
	cases := []struct {
		args    []string
		code    int
		message string
	}{
		{[]string{"-help"}, app.ExitOK, "-output"},
		{nil, app.ExitError, "ошибка:"},
		{[]string{"-unknown"}, app.ExitError, "ошибка:"},
		{[]string{"-output"}, app.ExitError, "ошибка:"},
		{[]string{"-output", "out.json", "extra"}, app.ExitError, "ошибка:"},
	}
	for _, tc := range cases {
		t.Run(strings.Join(tc.args, " "), func(t *testing.T) {
			code, stdout, stderr := runCLI(t, binary, t.TempDir(), "{}", tc.args)
			if code != tc.code || stdout != "" || !strings.Contains(stderr, tc.message) {
				t.Fatalf("код %d, stdout %q, stderr %q", code, stdout, stderr)
			}
		})
	}
}

// checkCLIOutputError проверяет файловую ошибку через реальный процесс.
func checkCLIOutputError(t *testing.T, binary string) {
	args := []string{"-output", filepath.Join("missing", "result.json")}
	code, stdout, stderr := runCLI(t, binary, t.TempDir(), "{}", args)
	if code != app.ExitError || stdout != "" || !strings.Contains(stderr, "выходного файла") {
		t.Fatalf("код %d, stdout %q, stderr %q", code, stdout, stderr)
	}
}
