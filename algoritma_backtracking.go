package main

// algoritma_backtracking.go — Algoritma 3: Rekursif Murni (Backtracking, tanpa memoization).

import "time"

// ============================================================================
// 3. ALGORITMA REKURSIF MURNI: Backtracking (Tanpa Memoization)
// Relasi Rekurensi Worst Case: C(0) = 0, C(n) = 2C(n-1) + 1 = 2^n - 1 => O(2^n)
// ============================================================================

// telusuriBacktrack mencoba semua kombinasi ambil/lewati secara rekursif murni.
func telusuriBacktrack(
	items []Destination,
	jumlahRombongan int,
	anggaran int,
	idx int,
	biayaSekarang int,
	nilaiSekarang int,
	pilihanSaatIni []bool,
	nilaiTerbaik *int,
	pilihanTerbaik []bool,
) {
	// Basis: jika semua n destinasi sudah diperiksa (sisa = 0), maka C(0) = 0
	if idx == len(items) {//pengecekan base case yaitu jika semua destinasi sudah diperiksa (0)
		if nilaiSekarang > *nilaiTerbaik {
			*nilaiTerbaik = nilaiSekarang
			copy(pilihanTerbaik, pilihanSaatIni)
		}
		return
	}

	// Cabang 1: Lewati destinasi ke-idx -> C(n-1)
	pilihanSaatIni[idx] = false
	telusuriBacktrack(items, jumlahRombongan, anggaran, idx+1, biayaSekarang, nilaiSekarang, pilihanSaatIni, nilaiTerbaik, pilihanTerbaik)

	var biayaItem int = items[idx].Price * jumlahRombongan

	// OPERASI DASAR ini mas dibawah ni jan liat yang lain lain lagi udaa fokus yang bawah ni faiz
	if biayaSekarang+biayaItem <= anggaran {
		// Cabang 2: Ambil destinasi ke-idx -> C(n-1) pada worst case
		pilihanSaatIni[idx] = true
		telusuriBacktrack(items, jumlahRombongan, anggaran, idx+1, biayaSekarang+biayaItem, nilaiSekarang+hitungNilai(items[idx]), pilihanSaatIni, nilaiTerbaik, pilihanTerbaik)
		pilihanSaatIni[idx] = false
	}
}

func solveRecursiveBacktrack(items []Destination, jumlahRombongan, anggaran int) AlgorithmResult {//fungsi pembungkus untuk menjalankan algoritma rekursif murni (backtracking)
	if len(items) > 25 {
		return AlgorithmResult{
			Algorithm:  "Rekursif Murni (Backtracking)",
			Complexity: "O(2^n)",
			Note:       "Dilewati karena n > 25 (kompleksitas O(2^n) terlalu lama untuk n besar).",
		}
	}

	var mulai time.Time = time.Now()
	var n int = len(items)
	var nilaiTerbaik int = 0
	var pilihanTerbaik []bool = make([]bool, n)
	var pilihanSaatIni []bool = make([]bool, n)

	telusuriBacktrack(items, jumlahRombongan, anggaran, 0, 0, 0, pilihanSaatIni, &nilaiTerbaik, pilihanTerbaik)

	var terpilih []Destination
	var totalBiaya int = 0
	var i int
	for i = 0; i < n; i++ {
		if pilihanTerbaik[i] {
			terpilih = append(terpilih, items[i])
			totalBiaya += items[i].Price * jumlahRombongan
		}
	}

	var durasiUs float64 = float64(time.Since(mulai).Nanoseconds()) / 1000.0
	return AlgorithmResult{
		Algorithm:     "Rekursif Murni (Backtracking)",
		SelectedItems: terpilih,
		TotalRating:   float64(nilaiTerbaik) / 10.0,
		TotalCost:     totalBiaya,
		DurationUs:    durasiUs,
		Complexity:    "O(2^n)",
	}
}
