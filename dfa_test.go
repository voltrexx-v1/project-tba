package main

import (
	"reflect"
	"strings"
	"testing"
)

type dfaCase struct {
	input string
	want  string // token terminal, atau Rejected
}

func runDFACases(t *testing.T, name string, f func(string) string, cases []dfaCase) {
	t.Helper()
	for _, tc := range cases {
		if got := f(tc.input); got != tc.want {
			t.Errorf("%s(%q) = %q, want %q", name, tc.input, got, tc.want)
		}
	}
}

func TestDfaVariable(t *testing.T) {
	runDFACases(t, "dfaVariable", dfaVariable, []dfaCase{
		{"total", "VAR"}, {"_", "VAR"}, {"_data", "VAR"}, {"__1", "VAR"},
		{"nilai1", "VAR"}, {"A9_b", "VAR"}, {"x", "VAR"},
		{"", Rejected}, {"2total", Rejected}, {"1", Rejected}, {"a b", Rejected},
		{"a-b", Rejected}, {"@x", Rejected}, {"a.b", Rejected}, {"=", Rejected},
	})
}

func TestDfaInteger(t *testing.T) {
	runDFACases(t, "dfaInteger", dfaInteger, []dfaCase{
		{"0", "INT_LIT"}, {"500", "INT_LIT"}, {"2026", "INT_LIT"}, {"0123", "INT_LIT"},
		{"", Rejected}, {"3.14", Rejected}, {"12a", Rejected}, {"a12", Rejected},
		{"-5", Rejected}, {" 5", Rejected},
	})
}

func TestDfaAssignOp(t *testing.T) {
	runDFACases(t, "dfaAssignOp", dfaAssignOp, []dfaCase{
		{"=", "ASSIGN"},
		{"", Rejected}, {"==", Rejected}, {"+=", Rejected}, {"a", Rejected},
	})
}

func TestDfaArithOp(t *testing.T) {
	runDFACases(t, "dfaArithOp", dfaArithOp, []dfaCase{
		{"+", "ARITH_OP"}, {"-", "ARITH_OP"}, {"*", "ARITH_OP"}, {"/", "ARITH_OP"},
		{"", Rejected}, {"++", Rejected}, {"+-", Rejected}, {"%", Rejected}, {"=", Rejected},
	})
}

func TestDfaDelimiter(t *testing.T) {
	runDFACases(t, "dfaDelimiter", dfaDelimiter, []dfaCase{
		{"(", "LPAREN"}, {")", "RPAREN"}, {";", "SEMI"},
		{"", Rejected}, {"()", Rejected}, {";;", Rejected}, {"{", Rejected}, {",", Rejected},
	})
}

func TestClassifyLexeme(t *testing.T) {
	valid := map[string]string{
		"total": "VAR", "_data": "VAR", "0": "INT_LIT", "2026": "INT_LIT",
		"=": "ASSIGN", "+": "ARITH_OP", "/": "ARITH_OP",
		"(": "LPAREN", ")": "RPAREN", ";": "SEMI",
	}
	for in, want := range valid {
		got, ok := ClassifyLexeme(in)
		if !ok || got.Type != want || got.Lexeme != in {
			t.Errorf("ClassifyLexeme(%q) = (%+v, %v), want type %q", in, got, ok, want)
		}
	}
	for _, in := range []string{"", "2total", "3.14", "@harga", "!", "==", "++", "a-b"} {
		if _, ok := ClassifyLexeme(in); ok {
			t.Errorf("%q seharusnya rejected", in)
		}
	}
}

func TestClassifyAllExample(t *testing.T) {
	lexemes := []string{"total", "=", "(", "harga", "+", "500", ")", "*", "jumlah", ";"}
	got, ok := ClassifyAll(lexemes)
	if !ok {
		t.Fatal("contoh seharusnya diterima")
	}
	want := []string{"VAR", "ASSIGN", "LPAREN", "VAR", "ARITH_OP", "INT_LIT", "RPAREN", "ARITH_OP", "VAR", "SEMI"}
	types := make([]string, 0, len(got))
	for _, tk := range got {
		types = append(types, tk.Type)
	}
	if !reflect.DeepEqual(types, want) {
		t.Fatalf("got %v, want %v", types, want)
	}
}

func TestClassifyAllRejectsWholeInput(t *testing.T) {
	if tokens, ok := ClassifyAll([]string{"total", "=", "2total", ";"}); ok || tokens != nil {
		t.Fatal("seluruh input harus rejected jika satu lexeme tidak valid")
	}
}

// Contoh acc.cpp / rej.cpp dari PDF, dalam bentuk lexeme hasil Splitter.
func TestAccAndRejExamples(t *testing.T) {
	acc := []string{"total", "=", "(", "(", "harga", "+", "500", ")", "*", "jumlah", ")", ";"}
	tokens, ok := ClassifyAll(acc)
	if !ok || len(tokens) != 12 {
		t.Fatalf("acc.cpp seharusnya diterima (12 token), got ok=%v len=%d", ok, len(tokens))
	}

	rej := []string{"2total", "=", "10", "+", "3.14", ";"}
	if _, ok := ClassifyAll(rej); ok {
		t.Fatal("rej.cpp seharusnya Syntax Error")
	}
}

func TestTraceMatchesRun(t *testing.T) {
	for _, in := range []string{"", "total", "_a1", "2total", "500", "3.14", "=", "+", "(", ")", ";", "==", "@"} {
		for _, e := range dfaTable {
			_, got := e.d.trace(in)
			if want := e.d.run(in); got != want {
				t.Errorf("%s trace(%q)=%q, run=%q", e.name, in, got, want)
			}
		}
	}
}

func TestTraceLexemeText(t *testing.T) {
	out := TraceLexeme("2total")
	if !strings.Contains(out, "-'2'-> dead") || !strings.Contains(out, "semua DFA rejected") {
		t.Errorf("trace 2total tidak sesuai:\n%s", out)
	}
}
