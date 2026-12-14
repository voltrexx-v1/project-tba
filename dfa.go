package main

// Rejected dikembalikan oleh setiap fungsi DFA jika string tidak diterima.
const Rejected = "rejected"

// dead adalah dead state (trap state): sekali masuk, string pasti ditolak.
const dead = -1

type Token struct {
	Lexeme string
	Type   string
}

// dfa adalah representasi eksplisit sebuah DFA:
//   - start : state awal
//   - final : himpunan state akhir -> token terminal yang dikembalikan
//   - next  : fungsi transisi delta(state, simbol); mengembalikan dead jika tidak ada transisi
type dfa struct {
	start int
	final map[int]string
	next  func(state int, c byte) int
}

// run menjalankan DFA pada string s dan mengembalikan token terminal
// (jika berakhir di final state) atau Rejected.
func (d dfa) run(s string) string {
	state := d.start
	for i := 0; i < len(s); i++ {
		state = d.next(state, s[i])
		if state == dead {
			return Rejected
		}
	}
	if tok, ok := d.final[state]; ok {
		return tok
	}
	return Rejected
}

func isLetter(c byte) bool { return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') }
func isDigit(c byte) bool  { return c >= '0' && c <= '9' }

// ---------------------------------------------------------------
// DFA 1 - Variable. States: q0 (awal), q1 (final).
//
//	q0 --huruf/_--> q1 ; q1 --huruf/digit/_--> q1
//
// ---------------------------------------------------------------
var variableDFA = dfa{
	start: 0,
	final: map[int]string{1: "VAR"},
	next: func(state int, c byte) int {
		switch state {
		case 0:
			if isLetter(c) || c == '_' {
				return 1
			}
		case 1:
			if isLetter(c) || isDigit(c) || c == '_' {
				return 1
			}
		}
		return dead
	},
}

// ---------------------------------------------------------------
// DFA 2 - Integer. States: q0 (awal), q1 (final).
//
//	q0 --digit--> q1 ; q1 --digit--> q1
//
// ---------------------------------------------------------------
var integerDFA = dfa{
	start: 0,
	final: map[int]string{1: "INT_LIT"},
	next: func(state int, c byte) int {
		if (state == 0 || state == 1) && isDigit(c) {
			return 1
		}
		return dead
	},
}

// ---------------------------------------------------------------
// DFA 3 - Assignment. States: q0 (awal), q1 (final).
//
//	q0 --'='--> q1
//
// ---------------------------------------------------------------
var assignDFA = dfa{
	start: 0,
	final: map[int]string{1: "ASSIGN"},
	next: func(state int, c byte) int {
		if state == 0 && c == '=' {
			return 1
		}
		return dead
	},
}

// ---------------------------------------------------------------
// DFA 4 - Arithmetic. States: q0 (awal), q1 (final).
//
//	q0 --'+' | '-' | '*' | '/'--> q1
//
// ---------------------------------------------------------------
var arithDFA = dfa{
	start: 0,
	final: map[int]string{1: "ARITH_OP"},
	next: func(state int, c byte) int {
		if state == 0 {
			switch c {
			case '+', '-', '*', '/':
				return 1
			}
		}
		return dead
	},
}

// ---------------------------------------------------------------
// DFA 5 - Delimiter. States: q0 (awal), q1, q2, q3 (semuanya final).
//
//	q0 --'('--> q1 (LPAREN) ; q0 --')'--> q2 (RPAREN) ; q0 --';'--> q3 (SEMI)
//
// ---------------------------------------------------------------
var delimiterDFA = dfa{
	start: 0,
	final: map[int]string{1: "LPAREN", 2: "RPAREN", 3: "SEMI"},
	next: func(state int, c byte) int {
		if state == 0 {
			switch c {
			case '(':
				return 1
			case ')':
				return 2
			case ';':
				return 3
			}
		}
		return dead
	},
}

// Kelima fungsi DFA: semuanya mengembalikan token terminal atau Rejected.
func dfaVariable(s string) string  { return variableDFA.run(s) }
func dfaInteger(s string) string   { return integerDFA.run(s) }
func dfaAssignOp(s string) string  { return assignDFA.run(s) }
func dfaArithOp(s string) string   { return arithDFA.run(s) }
func dfaDelimiter(s string) string { return delimiterDFA.run(s) }

// dfaFuncs berurutan sesuai prioritas pada tabel spesifikasi.
var dfaFuncs = []func(string) string{
	dfaVariable,  // 1
	dfaInteger,   // 2
	dfaAssignOp,  // 3
	dfaArithOp,   // 4
	dfaDelimiter, // 5
}

// ClassifyLexeme mencoba setiap DFA sesuai prioritas.
// Mengembalikan token dari DFA pertama yang menerima, atau false jika semua rejected.
func ClassifyLexeme(s string) (Token, bool) {
	for _, f := range dfaFuncs {
		if typ := f(s); typ != Rejected {
			return Token{Lexeme: s, Type: typ}, true
		}
	}
	return Token{}, false
}

// ClassifyAll mengklasifikasikan seluruh lexeme. Satu lexeme rejected
// membuat seluruh input rejected (tokens nil, ok false).
func ClassifyAll(lexemes []string) ([]Token, bool) {
	tokens := make([]Token, 0, len(lexemes))
	for _, lx := range lexemes {
		t, ok := ClassifyLexeme(lx)
		if !ok {
			return nil, false
		}
		tokens = append(tokens, t)
	}
	return tokens, true
}
