package language

import (
	"encoding/json"
	"fmt"
	"strings"
)

// evaluate вычисляет все объявления по порядку, затем итоговое значение.
// Константы доступны только после объявления; повторное объявление запрещено.
func (d *Document) evaluate() (any, error) {
	constants := make(map[string]any)
	for _, declaration := range d.Declarations {
		if _, exists := constants[declaration.Name]; exists {
			return nil, fmt.Errorf("%s: повторное объявление константы %q",
				declaration.Pos, declaration.Name)
		}
		value, err := declaration.Value.evaluate(constants)
		if err != nil {
			return nil, err
		}
		constants[declaration.Name] = value
	}
	return d.Result.evaluate(constants)
}

// evaluate преобразует узел в JSON-совместимое значение без потери точности.
func (v *Value) evaluate(constants map[string]any) (any, error) {
	if v.Number != nil {
		return normalizeNumber(*v.Number), nil
	}
	if v.Reference != nil {
		return v.Reference.evaluate(constants)
	}
	return v.Object.evaluate(constants)
}

// evaluate подставляет вычисленную константу, не меняя её содержимое.
func (r *Reference) evaluate(constants map[string]any) (any, error) {
	value, exists := constants[r.Name]
	if !exists {
		return nil, fmt.Errorf("%s: неизвестная константа %q", r.Pos, r.Name)
	}
	return value, nil
}

// evaluate собирает словарь и запрещает неоднозначные повторные имена.
func (d *Dictionary) evaluate(constants map[string]any) (map[string]any, error) {
	result := make(map[string]any)
	for _, entry := range d.Entries {
		if _, exists := result[entry.Name]; exists {
			return nil, fmt.Errorf("%s: повторное имя %q", entry.Pos, entry.Name)
		}
		value, err := entry.Value.evaluate(constants)
		if err != nil {
			return nil, err
		}
		result[entry.Name] = value
	}
	return result, nil
}

// normalizeNumber убирает ведущие нули и дополняет дробную часть для JSON.
func normalizeNumber(raw string) json.Number {
	integer, fraction, _ := strings.Cut(raw, ".")
	integer = strings.TrimLeft(integer, "0")
	if integer == "" {
		integer = "0"
	}
	if fraction == "" {
		fraction = "0"
	}
	return json.Number(integer + "." + fraction)
}
