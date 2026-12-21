package main

import (
	"fmt"
	"os"
	"strings"
)

func formatDaftarLexeme(daftar []string) string {
	hasil := make([]string, len(daftar))
	for i, item := range daftar {
		hasil[i] = fmt.Sprintf("%q", item)
	}
	return "[" + strings.Join(hasil, ", ") + "]"
}

func hitungLebarKolom(daftar []string) int {
	lebar := 6
	for _, item := range daftar {
		if len(item) > lebar {
			lebar = len(item)
		}
	}
	return lebar
}

func main() {
	fmt.Println("================================")
	fmt.Println("       MULTI-DFA TBA")
	fmt.Println("================================")
	fmt.Println()

	// Validasi argumen path file dari command line.
	if len(os.Args) < 2 {
		fmt.Println("Error: Lokasi file C++ belum dimasukkan.")
		fmt.Println("Cara penggunaan: go run . <path_file>")
		fmt.Println(`Contoh: go run . test/coba.cpp`)
		fmt.Println(`Contoh path dengan spasi: go run . "D:\Materi Kuliah\TBA\input.cpp"`)
		return
	}

	namaFile := os.Args[1]
	fmt.Printf("File: %s\n\n", namaFile)

	isiFile, err := os.ReadFile(namaFile)
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Printf("Error: File \"%s\" tidak ditemukan.\n", namaFile)
		} else {
			fmt.Printf("Error: File \"%s\" tidak dapat dibaca (%v).\n", namaFile, err)
		}
		return
	}

	hasil := Split(string(isiFile))

	if len(hasil) == 0 {
		fmt.Printf("Error: File \"%s\" kosong atau tidak berisi lexeme.\n", namaFile)
		return
	}

	fmt.Println("Hasil Splitter:")
	fmt.Println(formatDaftarLexeme(hasil))
	fmt.Println()

	fmt.Println("Hasil Klasifikasi:")
	lebar := hitungLebarKolom(hasil)

	tokens, ok := ClassifyAll(hasil)
	if !ok {
		for _, lexeme := range hasil {
			token, valid := ClassifyLexeme(lexeme)
			if !valid {
				fmt.Printf("%-*s -> TIDAK DIKENALI\n", lebar, lexeme)
				fmt.Println()
				fmt.Println("Status: SYNTAX ERROR")
				fmt.Printf("Keterangan: Lexeme %q tidak dikenali oleh kelima DFA.\n", lexeme)
				return
			}
			fmt.Printf("%-*s -> %s\n", lebar, token.Lexeme, token.Type)
		}
		return
	}

	for _, token := range tokens {
		fmt.Printf("%-*s -> %s\n", lebar, token.Lexeme, token.Type)
	}

	fmt.Println()
	fmt.Println("Status: DITERIMA")
}
