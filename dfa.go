package main

const Rejected = "rejected"

type Token struct {
	Lexeme string
	Type   string
}

func huruf(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func angka(c byte) bool {
	return c >= '0' && c <= '9'
}

func dfaVariable(teks string) string {
	if len(teks) == 0 {
		return Rejected
	}

	pertama := teks[0]
	if !huruf(pertama) && pertama != '_' {
		return Rejected
	}

	for i := 1; i < len(teks); i++ {
		c := teks[i]
		if !huruf(c) && !angka(c) && c != '_' {
			return Rejected
		}
	}

	return "VAR"
}

func dfaInteger(teks string) string {
	if len(teks) == 0 {
		return Rejected
	}

	for i := 0; i < len(teks); i++ {
		if !angka(teks[i]) {
			return Rejected
		}
	}

	return "INT_LIT"
}

func dfaAssignOp(teks string) string {
	if len(teks) != 1 {
		return Rejected
	}

	if teks[0] == '=' {
		return "ASSIGN"
	}

	return Rejected
}

func dfaArithOp(teks string) string {
	if len(teks) != 1 {
		return Rejected
	}

	switch teks[0] {
	case '+', '-', '*', '/':
		return "ARITH_OP"
	}

	return Rejected
}

func dfaDelimiter(teks string) string {
	if len(teks) != 1 {
		return Rejected
	}

	switch teks[0] {
	case '(':
		return "LPAREN"
	case ')':
		return "RPAREN"
	case ';':
		return "SEMI"
	}

	return Rejected
}

func ClassifyLexeme(teks string) (Token, bool) {
	if jenis := dfaVariable(teks); jenis != Rejected {
		return Token{Lexeme: teks, Type: jenis}, true
	}
	if jenis := dfaInteger(teks); jenis != Rejected {
		return Token{Lexeme: teks, Type: jenis}, true
	}
	if jenis := dfaAssignOp(teks); jenis != Rejected {
		return Token{Lexeme: teks, Type: jenis}, true
	}
	if jenis := dfaArithOp(teks); jenis != Rejected {
		return Token{Lexeme: teks, Type: jenis}, true
	}
	if jenis := dfaDelimiter(teks); jenis != Rejected {
		return Token{Lexeme: teks, Type: jenis}, true
	}

	return Token{}, false
}

func ClassifyAll(lexemes []string) ([]Token, bool) {
	tokens := make([]Token, 0, len(lexemes))

	for _, lexeme := range lexemes {
		token, ok := ClassifyLexeme(lexeme)
		if !ok {
			return nil, false
		}
		tokens = append(tokens, token)
	}

	return tokens, true
}
