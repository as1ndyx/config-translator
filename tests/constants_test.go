package tests

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/as1ndyx/config-translator/src/language"
)

// TestConstants проверяет числа, псевдонимы, словари и вложенные подстановки.
func TestConstants(t *testing.T) {
	cases := []struct{ input, want string }{
		{"var a=001.20; ?(a)", "1.20"},
		{"var a=0.; var b=?(a); ?(b)", "0.0"},
		{"var a={}; ?(a)", "{}"},
		{"var a=1.; var A=2.; {a=?(a) A=?(A)}", `{"A":2.0,"a":1.0}`},
		{"var a={b={c=2.}}; ?(a)", `{"b":{"c":2.0}}`},
		{"var a=1.; var b={v=?(a)}; {x=?(b) y={z=?(b)}}",
			`{"x":{"v":1.0},"y":{"z":{"v":1.0}}}`},
		{"var a={n=1.}; var b=?(a); {x=?(a) y=?(b)}", `{"x":{"n":1.0},"y":{"n":1.0}}`},
		{"var a=1.; {a=2. b=?(a)}", `{"a":2.0,"b":1.0}`},
		{"var a=1.; {}", "{}"},
		{"var var=1.; {var=?(var)}", `{"var":1.0}`},
		{"var _=2.; var a_b= ? ( _ ); ?(a_b)", "2.0"},
		{"\r\nvar a = 1.;\r\n\t?(a)\r\n", "1.0"},
		{"var a=123456789012345678901234567890.001; ?(a)", "123456789012345678901234567890.001"},
	}
	for _, tc := range cases {
		t.Run(tc.input, func(t *testing.T) {
			t.Parallel()
			assertTranslation(t, tc.input, tc.want)
		})
	}
}

// assertTranslation сравнивает JSON без округления длинных чисел.
func assertTranslation(t *testing.T, input, want string) {
	t.Helper()
	value, err := language.Parse(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(value)
	if err != nil || string(data) != want {
		t.Fatalf("получено %s, ошибка %v; ожидается %s", data, err, want)
	}
}

// TestConstantErrors проверяет область видимости, повторы и позиции ошибок.
func TestConstantErrors(t *testing.T) {
	cases := []struct{ input, position, message string }{
		{"?(missing)", "stdin:1:1", `неизвестная константа "missing"`},
		{"var a=1.;\nvar a=2.; ?(a)", "stdin:2:1", `повторное объявление константы "a"`},
		{"var a=?(a); ?(a)", "stdin:1:7", `неизвестная константа "a"`},
		{"var a=?(b); var b=1.; ?(a)", "stdin:1:7", `неизвестная константа "b"`},
		{"var a=?(b); var b=?(a); ?(a)", "stdin:1:7", `неизвестная константа "b"`},
		{"var a=1.; {x=?(A)}", "stdin:1:14", `неизвестная константа "A"`},
		{"var a={x=?(a)}; ?(a)", "stdin:1:10", `неизвестная константа "a"`},
		{"var a={x=1. x=2.}; {}", "stdin:1:13", `повторное имя "x"`},
		{"var unused=?(missing); {}", "stdin:1:12", `неизвестная константа "missing"`},
		{"{a=1. b=?(a)}", "stdin:1:9", `неизвестная константа "a"`},
	}
	for _, tc := range cases {
		t.Run(tc.input, func(t *testing.T) {
			_, err := language.Parse(strings.NewReader(tc.input))
			if err == nil {
				t.Fatal("ожидалась ошибка")
			}
			if !strings.Contains(err.Error(), tc.position) || !strings.Contains(err.Error(), tc.message) {
				t.Fatalf("ожидались %s и %s, получено %v", tc.position, tc.message, err)
			}
		})
	}
}

// TestConstantSyntaxErrors проверяет разделители и размещение объявлений.
func TestConstantSyntaxErrors(t *testing.T) {
	inputs := []string{
		"var a=1. ?(a)", "var a=1.;", "var a1=1.; {}", "var =1.; {}",
		"var a=1; {}", "var a=; {}", "var a=1.; ?a", "var a=1.; ?()",
		"var a=1.; ?(a", "var a=1.; ?(a))", "var a=1.; ?(a);",
		"var a=1.; ?(a) {}", "{} var a=1.;", "{var a=1.; x=?(a)}",
		"var a={var b=1.;}; {}", "Var a=1.; {}", "variable a=1.; {}",
	}
	for _, input := range inputs {
		t.Run(input, func(t *testing.T) {
			_, err := language.Parse(strings.NewReader(input))
			if err == nil || !strings.Contains(err.Error(), "синтаксическая ошибка:") {
				t.Fatalf("ожидалась синтаксическая ошибка, получено %v", err)
			}
		})
	}
}

// TestConstantIsolation проверяет отсутствие общих констант между документами.
func TestConstantIsolation(t *testing.T) {
	assertTranslation(t, "var a=1.; ?(a)", "1.0")
	if _, err := language.Parse(strings.NewReader("?(a)")); err == nil {
		t.Fatal("константа перешла из предыдущего документа")
	}
	assertTranslation(t, "var a=2.; ?(a)", "2.0")
	if _, err := language.Parse(strings.NewReader("var a=3.; ?(missing)")); err == nil {
		t.Fatal("ожидалась ошибка неизвестного имени")
	}
	if _, err := language.Parse(strings.NewReader("?(a)")); err == nil {
		t.Fatal("константа сохранилась после ошибочного документа")
	}
}
