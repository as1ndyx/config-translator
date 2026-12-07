// Package app содержит CLI первого этапа домашней работы.
package app

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/as1ndyx/config-translator/src/language"
)

// ExitOK и ExitError определяют успешное и ошибочное завершение CLI.
const (
	ExitOK      = 0
	ExitError   = 1
	noArguments = 0
)

// Run читает stdin и сохраняет JSON; ошибки и справка выводятся в stderr.
func Run(args []string, input io.Reader, diagnostics io.Writer) int {
	output, err := parseFlags(args, diagnostics)
	if errors.Is(err, flag.ErrHelp) {
		return ExitOK
	}
	if err == nil {
		err = translate(input, output)
	}
	if err != nil {
		fmt.Fprintf(diagnostics, "ошибка: %v\n", err)
		return ExitError
	}
	return ExitOK
}

// parseFlags требует -output и отклоняет позиционные аргументы.
func parseFlags(args []string, diagnostics io.Writer) (string, error) {
	flags := flag.NewFlagSet("config-translator", flag.ContinueOnError)
	flags.SetOutput(diagnostics)
	output := flags.String("output", "", "путь к выходному JSON (обязательно)")
	if err := flags.Parse(args); err != nil {
		return "", err
	}
	if flags.NArg() != noArguments {
		return "", fmt.Errorf("лишние позиционные аргументы")
	}
	if strings.TrimSpace(*output) == "" {
		return "", fmt.Errorf("укажите -output <путь к JSON>")
	}
	return *output, nil
}

// translate завершает разбор до записи, сохраняя старый файл при ошибке ввода.
func translate(input io.Reader, output string) error {
	value, err := language.Parse(input)
	if err != nil {
		return err
	}
	return writeJSON(output, value)
}
