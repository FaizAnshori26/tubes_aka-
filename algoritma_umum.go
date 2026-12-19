package main

// algoritma_umum.go — fungsi bantu yang dipakai bersama oleh ketiga algoritma.

import "math"

// Satuan biaya Rp 1.000 agar kapasitas W tetap efisien dalam tabel DP.
const satuanBiaya int = 1000

func hitungBerat(d Destination, jumlahRombongan int) int {
	var total int = d.Price * jumlahRombongan
	if total <= 0 {
		return 0
	}
	return (total + satuanBiaya - 1) / satuanBiaya
}

func hitungNilai(d Destination) int {
	return int(math.Round(d.Rating * 10))
}

// ukurRataRata menjalankan algoritma sebanyak trials kali untuk mendapat waktu rata-rata (µs).
func ukurRataRata(trials int, jalankan func() AlgorithmResult) AlgorithmResult {
	if trials < 1 {
		trials = 1
	}
	var totalWaktu float64 = 0
	var hasilTerakhir AlgorithmResult
	var t int
	for t = 0; t < trials; t++ {
		hasilTerakhir = jalankan()
		if hasilTerakhir.Note != "" {
			return hasilTerakhir
		}
		totalWaktu += hasilTerakhir.DurationUs
	}
	hasilTerakhir.DurationUs = totalWaktu / float64(trials)
	return hasilTerakhir
}
