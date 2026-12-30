# Kalkulator Nilai dan Predikat Mata Kuliah (Go)

Aplikasi berbasis CLI (Command Line Interface) menggunakan bahasa pemrograman **Go** untuk menghitung nilai akhir mata kuliah, konversi indeks/bobot huruf (A–E), status kelulusan, dan rata-rata IP semester.

## Anggota Kelompok 9
- **Fabian Putra Susanto** (103032600072)
- **Arryana Zahrani Sabhilla** (103032600091)

Fakultas Informatika — S1 Teknologi Informasi, Telkom University Bandung (2026)

## Fitur Utama
- Input jumlah mata kuliah dengan validasi minimal 1 mata kuliah.
- Input nilai komponen **Tugas**, **UTS**, dan **UAS** dengan validasi rentang `0–100`.
- Perhitungan otomatis nilai akhir dengan bobot:
  - Tugas: **30%**
  - UTS: **30%**
  - UAS: **40%**
- Konversi nilai akhir ke indeks dan bobot nilai (A sampai E).
- Penentuan status kelulusan (`Lulus` jika nilai akhir >= 50, `Tidak lulus` jika < 50).
- Perhitungan **IP Semester** (rata-rata bobot seluruh mata kuliah).
- Opsi perulangan (`y/n`) untuk menghitung ulang dari awal tanpa menutup program.

## Aturan Konversi Nilai
| Rentang Nilai Akhir | Indeks | Bobot | Status |
| :--- | :---: | :---: | :--- |
| >= 80 | A | 4.0 | Lulus |
| 70 – 79.99 | AB | 3.5 | Lulus |
| 65 – 69.99 | B | 3.0 | Lulus |
| 60 – 64.99 | BC | 2.5 | Lulus |
| 50 – 59.99 | C | 2.0 | Lulus |
| 40 – 49.99 | D | 1.0 | Tidak lulus |
| < 40 | E | 0.0 | Tidak lulus |

## Cara Menjalankan Program
1. Pastikan **Go** sudah terinstal di komputer.
2. Clone atau unduh repository ini:
   ```bash
   git clone [https://github.com/f2pmaster26-sketch/Kalkulator-nilai-mahasiswa.git](https://github.com/f2pmaster26-sketch/Kalkulator-nilai-mahasiswa.git)
   cd Kalkulator-nilai-mahasiswa
