
package main

import (
	"fmt"
	"os"
)

func main() {
	// Mengecek apakah nama file sudah diberikan
	if len(os.Args) < 2 {
		fmt.Println("Cara penggunaan: go run . <path_file>")
		return
	}

	// Membaca file
	namaFile := os.Args[1]
	isiFile, kesalahan := os.ReadFile(namaFile)

	if kesalahan != nil {
		fmt.Println("Gagal membaca file:", kesalahan)
		return
	}

	// Memanggil fungsi Split
	hasil := Split(string(isiFile))

	// Menampilkan hasil
	fmt.Print("[")
	for i, kata := range hasil {
		if i > 0 {
			fmt.Print(", ")
		}
		fmt.Printf("%q", kata)
	}
	fmt.Println("]")
}
