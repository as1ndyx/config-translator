// Package tests проверяет первый этап транслятора варианта №22.
package tests

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/as1ndyx/config-translator/src/language"
)

// TestParseValues проверяет числа, точность, пустые и вложенные словари.
func TestParseValues(t *testing.T) {
	cases := []struct{ input, want string }{
		{"0.", "0.0"}, {"001.2300", "1.2300"},
		{"123456789012345678901234567890.123", "123456789012345678901234567890.123"},
		{"{}", "{}"}, {"{a=1. B={_=2.5}}", `{"B":{"_":2.5},"a":1.0}`},
		{"\r\n{a=0.\tA=2.}\r\n", `{"A":2.0,"a":0.0}`},
		{"{var=1.}", `{"var":1.0}`},
	}
	for _, tc := range cases {
		t.Run(tc.input, func(t *testing.T) {
			value, err := language.Parse(strings.NewReader(tc.input))
			if err != nil {
				t.Fatal(err)
			}
			data, err := json.Marshal(value)
			if err != nil || string(data) != tc.want {
				t.Fatalf("получено %s, ошибка %v; ожидается %s", data, err, tc.want)
			}
		})
	}
}

// TestParseErrors запрещает конструкции вне грамматики этапа 1.
func TestParseErrors(t *testing.T) {
	inputs := []string{
		"", " ", "1", "-1.0", "+1.0", ".5", "1.0e2", "1.0 2.0",
		"{a1=1.}", "{я=1.}", "{a:1.}", "{a=1.,b=2.}", "{a=1.;}",
		"{a=}", "{a=1.", "{a=1.}}", "[]", `"text"`, "# comment\n{}",
		"{a=1. a=2.}", "{a={b=1. b=2.}}", "var a = 1.; {}", "?(a)",
	}
	for _, input := range inputs {
		t.Run(input, func(t *testing.T) {
			if _, err := language.Parse(strings.NewReader(input)); err == nil {
				t.Fatalf("ожидалась ошибка для %q", input)
			}
		})
	}
}

// TestErrorPosition проверяет положение синтаксической ошибки в тексте.
func TestErrorPosition(t *testing.T) {
	_, err := language.Parse(strings.NewReader("{\n a = 1\n}"))
	if err == nil || !strings.Contains(err.Error(), "stdin:2:6") {
		t.Fatalf("неверная позиция: %v", err)
	}
}
