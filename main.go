package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Cara penggunaan: go run . <path_file>")
		return
	}

	namaFile := os.Args[1]
	isiFile, err := os.ReadFile(namaFile)

	if err != nil {
		fmt.Println("Gagal membaca file:", err)
		return
	}

	// Tahap 1: Splitter
	hasil := Split(string(isiFile))

	fmt.Println("=== HASIL SPLITTER ===")
	fmt.Printf("%q\n", hasil)

	// Tahap 2: DFA
	fmt.Println("\n=== HASIL DFA ===")

	for _, lexeme := range hasil {
		token, ok := ClassifyLexeme(lexeme)

		if !ok {
			fmt.Printf("%q -> REJECTED\n", lexeme)
			fmt.Println("\nHASIL AKHIR: REJECTED")
			return
		}

		fmt.Printf("%q -> %s\n", token.Lexeme, token.Type)
	}

	fmt.Println("\nHASIL AKHIR: ACCEPTED")
}
