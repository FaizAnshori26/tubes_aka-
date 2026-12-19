package main

// algoritma_iteratif.go — Algoritma 1: Iteratif (Bottom-Up Dynamic Programming).

import "time"

// ============================================================================
// 1. ALGORITMA ITERATIF: Bottom-Up Dynamic Programming
// Kompleksitas Waktu: Sum(i=1..n) Sum(kap=0..W) 1 = n(W + 1) => Theta(n * W)
// ============================================================================
func solveIterativeDP(items []Destination, jumlahRombongan, anggaran int) AlgorithmResult {
	var mulai time.Time = time.Now()
	var n int = len(items)
	var W int = anggaran / satuanBiaya
	if W < 0 {
		W = 0
	}

	// Inisialisasi tabel dp[0..n][0..W] (baris 0 bernilai 0 sebagai basis)
	var dp [][]int = make([][]int, n+1)
	var i int
	for i = 0; i <= n; i++ {
		dp[i] = make([]int, W+1)
	}

	// Loop luar berjalan n kali (i = 1..n)
	var kap int
	for i = 1; i <= n; i++ {
		var berat int = hitungBerat(items[i-1], jumlahRombongan)
		var nilai int = hitungNilai(items[i-1])

		// Loop dalam berjalan W+1 kali (kap = 0..W)
		for kap = 0; kap <= W; kap++ {
			// Opsi 1: Lewati destinasi ke-i
			dp[i][kap] = dp[i-1][kap]

			// OPERASI DASAR: Uji apakah biaya destinasi ke-i muat di sisa kapasitas kap
			if berat <= kap {//operasi dasar
				// Opsi 2: Ambil destinasi ke-i
				var opsiAmbil int = dp[i-1][kap-berat] + nilai
				if opsiAmbil > dp[i][kap] {
					dp[i][kap] = opsiAmbil
				}
			}
		}
	}

	// Rekonstruksi daftar destinasi terpilih dari tabel dp
	var terpilih []Destination
	kap = W
	var totalBiaya int = 0
	for i = n; i > 0; i-- {
		if dp[i][kap] != dp[i-1][kap] {
			var item Destination = items[i-1]
			terpilih = append(terpilih, item)
			totalBiaya += item.Price * jumlahRombongan
			kap -= hitungBerat(item, jumlahRombongan)
		}
	}

	var j int
	for i, j = 0, len(terpilih)-1; i < j; i, j = i+1, j-1 {
		terpilih[i], terpilih[j] = terpilih[j], terpilih[i]
	}

	var durasiUs float64 = float64(time.Since(mulai).Nanoseconds()) / 1000.0
	return AlgorithmResult{
		Algorithm:     "Iteratif (Bottom-Up DP)",
		SelectedItems: terpilih,
		TotalRating:   float64(dp[n][W]) / 10.0,
		TotalCost:     totalBiaya,
		DurationUs:    durasiUs,
		Complexity:    "O(n × W)",
	}
}
