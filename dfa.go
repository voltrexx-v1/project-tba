package main

// Rejected dikembalikan oleh fungsi DFA jika lexeme ditolak (masuk dead state qd
// atau berakhir di state awal q0).
const Rejected = "rejected"

// Token menyimpan pasangan lexeme (potongan teks) dan jenis token hasilnya.
type Token struct {
	Lexeme string
	Type   string
}

// adalahHuruf memeriksa apakah karakter termasuk huruf a-z atau A-Z.
func adalahHuruf(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

// adalahAngka memeriksa apakah karakter termasuk angka 0-9.
func adalahAngka(c byte) bool {
	return c >= '0' && c <= '9'
}

// dfaVariable memeriksa apakah lexeme merupakan nama variabel yang valid (token VAR).
// Pemetaan konsep DFA (diimplementasikan dengan kondisi langsung):
// - String kosong tetap di state awal q0 -> ditolak.
// - Karakter pertama huruf atau '_' memindahkan state q0 -> q1; selain itu masuk qd (return Rejected).
// - Karakter berikutnya huruf, angka, atau '_' melakukan self-loop di q1; selain itu masuk qd.
// - Jika seluruh karakter selesai dibaca di q1, kembalikan token "VAR".
func dfaVariable(teks string) string {
	if len(teks) == 0 {
		return Rejected
	}

	// Pemeriksaan karakter pertama (transisi dari q0 ke q1).
	pertama := teks[0]
	if !adalahHuruf(pertama) && pertama != '_' {
		return Rejected
	}

	// Pemeriksaan karakter berikutnya (self-loop di q1).
	for i := 1; i < len(teks); i++ {
		c := teks[i]
		if !adalahHuruf(c) && !adalahAngka(c) && c != '_' {
			return Rejected
		}
	}

	return "VAR"
}

// dfaInteger memeriksa apakah lexeme merupakan bilangan bulat (token INT_LIT).
// Pemetaan konsep DFA (diimplementasikan dengan kondisi langsung):
// - String kosong tetap di state awal q0 -> ditolak.
// - Karakter pertama angka 0-9 memindahkan state q0 -> q1; selain itu masuk qd (return Rejected).
// - Karakter berikutnya angka 0-9 melakukan self-loop di q1; selain itu masuk qd.
// - Jika seluruh karakter selesai dibaca di q1, kembalikan token "INT_LIT".
func dfaInteger(teks string) string {
	if len(teks) == 0 {
		return Rejected
	}

	for i := 0; i < len(teks); i++ {
		if !adalahAngka(teks[i]) {
			return Rejected
		}
	}

	return "INT_LIT"
}

// dfaAssignOp memeriksa apakah lexeme adalah operator assignment '=' (token ASSIGN).
// Pemetaan konsep DFA (diimplementasikan dengan kondisi langsung):
// - String kosong tetap di q0 -> ditolak.
// - Jika panjang lebih dari 1, karakter tambahan membawa dari q1 ke qd -> ditolak.
// - Tepat satu karakter '=' memindahkan q0 -> q1 -> kembalikan "ASSIGN".
// - Karakter selain '=' membawa q0 -> qd -> ditolak.
func dfaAssignOp(teks string) string {
	if len(teks) != 1 {
		return Rejected
	}

	if teks[0] == '=' {
		return "ASSIGN"
	}

	return Rejected
}

// dfaArithOp memeriksa apakah lexeme adalah operator aritmatika tunggal (token ARITH_OP).
// Pemetaan konsep DFA (diimplementasikan dengan kondisi langsung):
// - String kosong tetap di q0 dan panjang > 1 masuk ke qd -> ditolak.
// - Tepat satu karakter '+', '-', '*', atau '/' memindahkan q0 -> q1 -> kembalikan "ARITH_OP".
// - Karakter lainnya membawa q0 -> qd -> ditolak.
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

// dfaDelimiter memeriksa apakah lexeme adalah delimiter tunggal '(', ')', atau ';'.
// Pemetaan konsep DFA (diimplementasikan dengan kondisi langsung):
// - String kosong tetap di q0 dan panjang > 1 masuk ke qd -> ditolak.
// - '(' -> LPAREN, ')' -> RPAREN, ';' -> SEMI (berakhir di state penerima q1).
// - Karakter lainnya membawa q0 -> qd -> ditolak.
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

// ClassifyLexeme memeriksa satu lexeme menggunakan lima DFA secara berurutan:
// 1. DFA Variable, 2. DFA Integer, 3. DFA Assignment, 4. DFA Arithmetic Operator, 5. DFA Delimiter.
// Mengembalikan Token dan true jika ada DFA yang menerima, atau Token kosong dan false jika semua menolak.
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

// ClassifyAll memeriksa seluruh daftar lexeme hasil Splitter tanpa mengubah urutannya.
// Jika semua lexeme diterima, fungsi mengembalikan seluruh slice Token dan true.
// Jika ada satu saja lexeme yang ditolak, fungsi mengembalikan nil dan false (Syntax Error).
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
