# Proyek TBA — Pengenalan Token Subset Bahasa C++ (Multi-DFA)

Proyek Tugas Besar mata kuliah **Teori Bahasa dan Automata (TBA)** untuk mengenali token pada subset bahasa C++ menggunakan **Splitter** dan **Multi-DFA (Deterministic Finite Automaton)** yang diimplementasikan dengan bahasa pemrograman **Go (Golang)**.

---

## Anggota Kelompok

| No | Nama | NIM | Peran |
|---:|---|---|---|
| 1 | **Muhammad Arief Nur Azziz** | `108072500012` | Leader |
| 2 | **I Gusti Putu Dennis Pratama** | `108072500095` | Anggota |
| 3 | **Fathan Ibrahamofiq** | `108072500037` | Anggota |

---

## Alur Kerja Program

```text
File C++ (.cpp)
      ↓
   Splitter (splitter.go)
      ↓
 Daftar Lexeme
      ↓
  Multi-DFA (dfa.go)
      ↓
Hasil Klasifikasi Token (DITERIMA) atau SYNTAX ERROR
```

1. Pengguna memasukkan lokasi/nama file `.cpp` melalui command line (mendukung path relatif maupun path absolut dengan spasi).
2. **Splitter** memecah kode sumber berdasarkan whitespace (`spasi`, `tab`, `newline`) dan simbol pemisah `(`, `)`, `;`, `=`, `+`, `-`, `*`, `/` menjadi daftar lexeme.
3. **Multi-DFA** menguji setiap lexeme secara berurutan menggunakan 5 fungsi DFA terpisah melalui `ClassifyLexeme()` dan `ClassifyAll()`.
4. Jika seluruh lexeme dikenali, program menampilkan daftar token beserta status **`DITERIMA`**. Jika ada satu saja lexeme yang ditolak seluruh DFA, program menampilkan lexeme bermasalah beserta status **`SYNTAX ERROR`**.

---

## Spesifikasi 5 DFA

Urutan prioritas pemeriksaan pada `ClassifyLexeme()`:

| Urutan | Fungsi DFA | Token Type | Aturan Singkat | Contoh Diterima | Contoh Ditolak |
|---:|---|---|---|---|---|
| 1 | `dfaVariable` | `VAR` | Diawali huruf (`a-z`, `A-Z`) atau `_`, diikuti huruf, angka (`0-9`), atau `_` (minimal 1 karakter) | `total`, `_nilai`, `data1`, `nilai_data` | `2total`, `123data`, `@nama` |
| 2 | `dfaInteger` | `INT_LIT` | Satu atau lebih angka `0-9` | `10`, `500`, `2026`, `12345` | `12a`, `3.14`, `abc` |
| 3 | `dfaAssignOp` | `ASSIGN` | Tepat satu karakter `=` | `=` | `==`, `===`, `:=`, `+` |
| 4 | `dfaArithOp` | `ARITH_OP` | Tepat satu operator `+`, `-`, `*`, atau `/` | `+`, `-`, `*`, `/` | `++`, `--`, `**`, `%` |
| 5 | `dfaDelimiter` | `LPAREN`, `RPAREN`, `SEMI` | Tepat satu karakter `(` (`LPAREN`), `)` (`RPAREN`), atau `;` (`SEMI`) | `(`, `)`, `;` | `((`, `))`, `;;`, `[` |

---

## State Transition Diagram (STD)

![State Transition Diagram DFA](std/Diagram%20Transisi%20DFA%20Lengkap.png)

> **Catatan:** Transisi untuk karakter di luar label panah pada setiap diagram secara implisit menuju **dead state (`qd`)** yang direpresentasikan pada kode dengan pengembalian `Rejected`.

---

## Struktur Proyek

```text
project-tba/
├── main.go          # Program utama, input file dinamis CLI, format output, dan penanganan error
├── splitter.go      # Pemecah source code C++ menjadi daftar lexeme
├── dfa.go           # Implementasi 5 fungsi DFA, ClassifyLexeme, dan ClassifyAll
├── go.mod           # Konfigurasi modul Go
├── README.md        # Dokumentasi proyek
├── std/             # Gambar State Transition Diagram DFA
│   └── Diagram Transisi DFA Lengkap.png
└── test/            # File uji C++
    ├── acc.cpp
    ├── rej.cpp
    ├── coba.cpp
    ├── coba2.cpp
    ├── coba3.cpp
    └── coba_error.cpp
```

---

## Cara Menjalankan Program

Pastikan **Go** sudah terpasang pada sistem Anda (minimal Go 1.22+).

### 1. Menjalankan File Contoh Bawaan

```bash
go run . test/acc.cpp
go run . test/rej.cpp
go run . test/coba.cpp
go run . test/coba2.cpp
go run . test/coba3.cpp
go run . test/coba_error.cpp
```

### 2. Menjalankan File C++ Buatan Sendiri

Anda dapat memasukkan lokasi file `.cpp` mana pun secara bebas. Jika lokasi file mengandung spasi, bungkus path dengan tanda kutip (`"`):

```bash
go run . contoh_sendiri.cpp
go run . "D:\Materi Kuliah\TBA\input.cpp"
```

---

## Contoh Output

### Input Diterima (`go run . test/coba.cpp`)

```text
================================
       MULTI-DFA TBA
================================

File: test/coba.cpp

Hasil Splitter:
["total", "=", "100", ";"]

Hasil Klasifikasi:
total  -> VAR
=      -> ASSIGN
100    -> INT_LIT
;      -> SEMI

Status: DITERIMA
```

### Input Ditolak (`go run . test/rej.cpp`)

```text
================================
       MULTI-DFA TBA
================================

File: test/rej.cpp

Hasil Splitter:
["2total", "=", "10", "+", "3.14", ";"]

Hasil Klasifikasi:
2total -> TIDAK DIKENALI

Status: SYNTAX ERROR
Keterangan: Lexeme "2total" tidak dikenali oleh kelima DFA.
```

---

## Batasan Program

Program ini hanya berfokus pada tahap **analisis leksikal** (pengenalan token per lexeme menggunakan lima DFA yang telah ditentukan), bukan pemeriksaan struktur tata bahasa (parser) C++ secara menyeluruh. Sebagai contoh, ekspresi seperti `total + ;` akan tetap berstatus `DITERIMA` karena ketiga lexeme di dalamnya (`total`, `+`, `;`) masing-masing valid secara leksikal menurut kelima DFA.
