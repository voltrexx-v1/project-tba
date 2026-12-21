package main

import (
	"fmt"
	"os"
	"strings"
)

// formatDaftarLexeme memformat slice lexeme agar mudah dibaca seperti ["total", "=", "100", ";"].
func formatDaftarLexeme(daftar []string) string {
	hasil := make([]string, len(daftar))
	for i, item := range daftar {
		hasil[i] = fmt.Sprintf("%q", item)
	}
	return "[" + strings.Join(hasil, ", ") + "]"
}

// hitungLebarKolom menentukan lebar minimum kolom lexeme agar tanda panah "->" sejajar rapi.
func hitungLebarKolom(daftar []string) int {
	lebar := 6
	for _, item := range daftar {
		if len(item) > lebar {
			lebar = len(item)
		}
	}
	return lebar
}

// Program utama Multi-DFA TBA.
// Catatan batasan: program ini hanya melakukan pengenalan token (analisis leksikal)
// berdasarkan lima DFA, bukan pemeriksaan struktur sintaks bahasa C++ secara penuh.
// Contohnya, "total + ;" tetap diterima karena setiap lexeme dikenali oleh kelima DFA.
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

	// Membaca isi file berdasarkan path dinamis dari pengguna.
	isiFile, err := os.ReadFile(namaFile)
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Printf("Error: File \"%s\" tidak ditemukan.\n", namaFile)
		} else {
			fmt.Printf("Error: File \"%s\" tidak dapat dibaca (%v).\n", namaFile, err)
		}
		return
	}

	// Tahap 1: Splitter memecah isi file C++ menjadi daftar lexeme.
	hasil := Split(string(isiFile))

	// Tangani kondisi file kosong atau hanya berisi whitespace.
	if len(hasil) == 0 {
		fmt.Printf("Error: File \"%s\" kosong atau tidak berisi lexeme.\n", namaFile)
		return
	}

	fmt.Println("Hasil Splitter:")
	fmt.Println(formatDaftarLexeme(hasil))
	fmt.Println()

	// Tahap 2: Multi-DFA memeriksa seluruh lexeme hasil Splitter.
	fmt.Println("Hasil Klasifikasi:")
	lebar := hitungLebarKolom(hasil)

	tokens, ok := ClassifyAll(hasil)
	if !ok {
		// Tampilkan hasil sampai ditemukan lexeme yang tidak dikenali.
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
