// Package language разбирает учебный язык варианта №22 с помощью Participle.
package language

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/alecthomas/participle/v2"
	"github.com/alecthomas/participle/v2/lexer"
)

// Value задаёт альтернативы грамматики этапа 1: число или словарь.
type Value struct {
	Number *string     `parser:"  @Number"`
	Object *Dictionary `parser:"| @@"`
}

// Dictionary описывает словарь с произвольной вложенностью.
type Dictionary struct {
	Entries []*Entry `parser:"'{' @@* '}'"`
}

// Entry хранит имя, значение и позицию для диагностики повторных ключей.
type Entry struct {
	Pos   lexer.Position
	Name  string `parser:"@Ident '='"`
	Value *Value `parser:"@@"`
}

var grammar = participle.MustBuild[Value](
	participle.Lexer(lexer.MustSimple([]lexer.SimpleRule{
		{Name: "whitespace", Pattern: `[ \t\r\n]+`},
		{Name: "Number", Pattern: `[0-9]+\.[0-9]*`},
		{Name: "Ident", Pattern: `[_a-zA-Z]+`},
		{Name: "Punct", Pattern: `[{}=]`},
	})),
)

// Parse разбирает весь stdin; лишние токены и неверный синтаксис запрещены.
// Этап 1: объявления var и обращения ?(имя) пока не поддерживаются.
func Parse(input io.Reader) (any, error) {
	tree, err := grammar.Parse("stdin", input)
	if err != nil {
		return nil, fmt.Errorf("синтаксическая ошибка: %w", err)
	}
	return tree.evaluate()
}

// evaluate преобразует узел в JSON-совместимое значение без потери точности.
func (v *Value) evaluate() (any, error) {
	if v.Number != nil {
		return normalizeNumber(*v.Number), nil
	}
	return v.Object.evaluate()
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

// evaluate собирает словарь и запрещает неоднозначные повторные имена.
func (d *Dictionary) evaluate() (map[string]any, error) {
	result := make(map[string]any)
	for _, entry := range d.Entries {
		if _, exists := result[entry.Name]; exists {
			return nil, fmt.Errorf("%s: повторное имя %q", entry.Pos, entry.Name)
		}
		value, err := entry.Value.evaluate()
		if err != nil {
			return nil, err
		}
		result[entry.Name] = value
	}
	return result, nil
}
