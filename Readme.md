📄 Dokumen Spesifikasi Program

Aplikasi CLI Kalkulator Sederhana – Bahasa Go

1. Deskripsi Program

Program ini adalah aplikasi Command Line Interface (CLI) Kalkulator Sederhana yang dibuat menggunakan bahasa pemrograman Go.
Tujuannya adalah memberikan sarana perhitungan aritmetika dasar secara cepat dan sederhana langsung dari terminal/command prompt.

Fungsi utama:

Melakukan operasi hitung dasar (penjumlahan, pengurangan, perkalian, pembagian).

Memberikan hasil perhitungan sesuai input pengguna.

2. Lingkup Fitur

Program mendukung fitur-fitur berikut:

Penjumlahan (+)

Pengurangan (-)

Perkalian (\*)

Pembagian (/)

3. Input dan Output

Input

User memasukkan dua buah angka (bilangan bulat atau desimal).

User memasukkan operator aritmetika (+, -, \*, /).

Output

Hasil perhitungan ditampilkan di terminal.

Jika input tidak valid, program akan menampilkan pesan error sederhana.

Contoh:

Masukkan angka pertama: 10
Masukkan operator (+ - _ /): _
Masukkan angka kedua: 5
Hasil: 50

4. Kebutuhan Fungsional

Program meminta input angka pertama dari user.

Program meminta input operator aritmetika.

Program meminta input angka kedua dari user.

Program memproses perhitungan berdasarkan operator.

Program menampilkan hasil perhitungan.

Jika terjadi kesalahan (misalnya pembagian dengan nol, operator tidak dikenal), program menampilkan pesan error.

5. Kebutuhan Non-Fungsional

Program berjalan di terminal/command prompt.

Input dan output berbasis teks (tidak ada GUI).

Error handling sederhana untuk input tidak valid.

Performa harus cepat (perhitungan instan).

Portabilitas: dapat dijalankan di sistem operasi utama (Windows, Linux, macOS) dengan Go runtime.

6. Contoh Use Case
   Use Case 1 – Operasi Penjumlahan
   User menjalankan program
   → Masukkan angka pertama: 7
   → Masukkan operator (+ - \* /): +
   → Masukkan angka kedua: 3
   → Output: Hasil: 10

Use Case 2 – Kesalahan Operator
User menjalankan program
→ Masukkan angka pertama: 8
→ Masukkan operator (+ - \* /): x
→ Output: Error: Operator tidak valid

Use Case 3 – Pembagian Nol
User menjalankan program
→ Masukkan angka pertama: 5
→ Masukkan operator (+ - \* /): /
→ Masukkan angka kedua: 0
→ Output: Error: Tidak bisa membagi dengan nol

7. Struktur Data dan Algoritma

Struktur Data:

Tipe data float64 digunakan untuk menyimpan angka agar bisa mendukung bilangan desimal.

Operator berupa string atau rune.

Algoritma:

Baca input angka pertama.

Baca input operator.

Baca input angka kedua.

Gunakan struktur switch untuk menentukan operasi sesuai operator.

Jika operator valid → lakukan operasi → tampilkan hasil.

Jika operator tidak valid atau pembagian nol → tampilkan pesan error.

8. Rencana Pengembangan

Untuk pengembangan lebih lanjut, program dapat ditingkatkan dengan fitur-fitur berikut:

Mendukung lebih banyak operasi matematika (pangkat, modulus, akar kuadrat, dsb).

Mendukung input ekspresi matematika langsung (misalnya 2+3\*5).

Menyimpan riwayat perhitungan (history).

Menyediakan opsi interaktif (looping sampai user keluar dengan perintah exit).

Dukungan format angka lebih kompleks (bilangan kompleks, pecahan).
