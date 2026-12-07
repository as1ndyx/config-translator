// Package language разбирает учебный язык варианта №22 с помощью Participle.
package language

import (
	"fmt"
	"io"

	"github.com/alecthomas/participle/v2"
	"github.com/alecthomas/participle/v2/lexer"
)

// Document содержит объявления констант и одно итоговое значение.
type Document struct {
	Declarations []*Declaration `parser:"@@*"`
	Result       *Value         `parser:"@@"`
}

// Declaration объявляет константу до итогового значения документа.
type Declaration struct {
	Pos   lexer.Position
	Name  string `parser:"'var' @Ident '='"`
	Value *Value `parser:"@@ ';'"`
}

// Reference хранит имя константы и позицию обращения к ней.
type Reference struct {
	Pos  lexer.Position
	Name string `parser:"'?' '(' @Ident ')'"`
}

// Value задаёт число, словарь или подстановку ранее объявленной константы.
type Value struct {
	Number    *string     `parser:"  @Number"`
	Object    *Dictionary `parser:"| @@"`
	Reference *Reference  `parser:"| @@"`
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

var grammar = participle.MustBuild[Document](
	participle.Lexer(lexer.MustSimple([]lexer.SimpleRule{
		{Name: "whitespace", Pattern: `[ \t\r\n]+`},
		{Name: "Number", Pattern: `[0-9]+\.[0-9]*`},
		{Name: "Ident", Pattern: `[_a-zA-Z]+`},
		{Name: "Punct", Pattern: `[{}=;?()]`},
	})),
)

// Parse разбирает весь stdin; лишние токены и неверный синтаксис запрещены.
// Этап 2: константы вычисляются последовательно в отдельном окружении документа.
func Parse(input io.Reader) (any, error) {
	tree, err := grammar.Parse("stdin", input)
	if err != nil {
		return nil, fmt.Errorf("синтаксическая ошибка: %w", err)
	}
	return tree.evaluate()
}
