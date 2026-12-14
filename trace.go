package main

import (
	"fmt"
	"strings"
)

// dfaEntry memasangkan nama DFA dengan definisinya, berurutan sesuai prioritas.
type dfaEntry struct {
	name string
	d    dfa
}

var dfaTable = []dfaEntry{
	{"dfaVariable", variableDFA},
	{"dfaInteger", integerDFA},
	{"dfaAssignOp", assignDFA},
	{"dfaArithOp", arithDFA},
	{"dfaDelimiter", delimiterDFA},
}

// trace menjalankan DFA seperti run(), tetapi mencatat jalur state.
// Contoh: "q0 -'2'-> dead" atau "q0 -'a'-> q1 -'b'-> q1".
func (d dfa) trace(s string) (string, string) {
	var sb strings.Builder
	state := d.start
	fmt.Fprintf(&sb, "q%d", state)
	for i := 0; i < len(s); i++ {
		state = d.next(state, s[i])
		if state == dead {
			fmt.Fprintf(&sb, " -'%c'-> dead", s[i])
			return sb.String(), Rejected
		}
		fmt.Fprintf(&sb, " -'%c'-> q%d", s[i], state)
	}
	if tok, ok := d.final[state]; ok {
		return sb.String(), tok
	}
	return sb.String(), Rejected
}

// TraceLexeme mengembalikan penjelasan langkah demi langkah untuk satu lexeme:
// setiap DFA dicoba sesuai prioritas sampai ada yang menerima.
func TraceLexeme(s string) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "Lexeme %q\n", s)
	for i, e := range dfaTable {
		path, res := e.d.trace(s)
		fmt.Fprintf(&sb, "  %d. %-12s %s => %s\n", i+1, e.name, path, res)
		if res != Rejected {
			return sb.String()
		}
	}
	sb.WriteString("  => semua DFA rejected\n")
	return sb.String()
}
