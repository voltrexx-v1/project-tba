package main

func cekSpasi(huruf byte) bool {
	return huruf == ' ' || huruf == '\t' || huruf == '\n' || huruf == '\r'
}

func cekSimbol(huruf byte) bool {
	switch huruf {
	case '(', ')', ';', '=', '+', '-', '*', '/':
		return true
	}
	return false
}

func Split(teks string) []string {
	var hasil []string
	kata := ""

	for i := 0; i < len(teks); i++ {
		huruf := teks[i]

		if cekSpasi(huruf) {
			if kata != "" {
				hasil = append(hasil, kata)
				kata = ""
			}
		} else if cekSimbol(huruf) {
			if kata != "" {
				hasil = append(hasil, kata)
				kata = ""
			}

			hasil = append(hasil, string(huruf))
		} else {
			kata += string(huruf)
		}
	}

	if kata != "" {
		hasil = append(hasil, kata)
	}

	return hasil
}
