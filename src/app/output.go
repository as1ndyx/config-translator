package app

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// writeJSON атомарно заменяет файл готовым JSON через временный файл рядом.
// При ошибке временный файл удаляется, исходный результат остаётся целым.
func writeJSON(path string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return fmt.Errorf("кодирование JSON: %w", err)
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".config-translator-*")
	if err != nil {
		return fmt.Errorf("создание выходного файла: %w", err)
	}
	defer os.Remove(file.Name())
	if _, err := file.Write(append(data, '\n')); err != nil {
		file.Close()
		return fmt.Errorf("запись JSON: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("закрытие JSON: %w", err)
	}
	if err := os.Rename(file.Name(), path); err != nil {
		return fmt.Errorf("сохранение JSON: %w", err)
	}
	return nil
}
