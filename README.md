# Optimasi Paket Wisata — Tugas Besar Analisis Kompleksitas Algoritma

Aplikasi web berbasis **Golang** untuk membandingkan efisiensi algoritma **Iteratif** dan **Rekursif** dalam menentukan paket wisata optimal dengan batasan kapasitas/anggaran rombongan berdasarkan *Indonesia Tourism Destination Dataset* (Kaggle).

## Cara Menjalankan

1. Pastikan Go (versi 1.21 atau lebih baru) sudah terpasang.
2. *(Opsional)* Unduh dataset `tourism_with_id.csv` dari Kaggle (`aprabowo/indonesia-tourism-destination`) dan letakkan di folder yang sama dengan `main.go`. Jika file CSV tidak ada, aplikasi otomatis menggunakan data sampel destinasi asli dari dataset tersebut.
3. Jalankan server:
   ```bash
   go run .
   ```
4. Buka browser dan akses:
   ```
   http://localhost:8080
   ```

## Algoritma yang Diimplementasikan

- **Iteratif (Bottom-Up Dynamic Programming):** Mengisi tabel DP secara berurutan dari submasalah terkecil. Kompleksitas waktu $O(n \cdot W)$.
- **Rekursif Memoization (Top-Down Dynamic Programming):** Memanggil fungsi rekursif dengan penyimpanan hasil submasalah (*memo table*). Kompleksitas waktu $O(n \cdot W)$ dengan tambahan *overhead* pemanggilan fungsi (*call stack*).
- **Rekursif Murni (Backtracking):** Menjelajahi seluruh kombinasi biner tanpa memoization. Kompleksitas waktu eksponensial $O(2^n)$ (dibatasi $n \le 25$ agar tidak *hang*).

## Struktur File

| File | Isi |
|---|---|
| `main.go` | Titik masuk: muat data, daftarkan route, jalankan server |
| `handler.go` | Handler endpoint HTTP (`/`, `/api/destinations`, `/api/optimize`, `/api/benchmark`) |
| `model.go` | Semua struct (Destination, request, response, dst.) |
| `data.go` | Baca CSV / data sampel, `siapkanDataset` |
| `algoritma_umum.go` | `satuanBiaya`, `hitungBerat`, `hitungNilai`, `ukurRataRata` |
| `algoritma_iteratif.go` | Algoritma 1: Iteratif Bottom-Up DP |
| `algoritma_rekursif_memo.go` | Algoritma 2: Rekursif Top-Down Memoization |
| `algoritma_backtracking.go` | Algoritma 3: Rekursif Murni Backtracking |
