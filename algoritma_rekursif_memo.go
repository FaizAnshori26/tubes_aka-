package main

// algoritma_rekursif_memo.go — Algoritma 2: Rekursif Top-Down (Memoization).

import "time"

// ============================================================================
// 2. ALGORITMA REKURSIF TOP-DOWN: Memoization
// Relasi Rekurensi Jumlah Uji: C(0) = 0, C(i) = C(i-1) + s_i <= n(W + 1) => O(n * W)
// ============================================================================

// cariMemoRekursif menghitung skor maksimal dari i destinasi pertama dengan kapasitas kap.
func cariMemoRekursif(items []Destination, jumlahRombongan int, memo [][]int, i int, kap int) int {
	// Basis: jika i == 0 (tidak ada destinasi tersisa), skor = 0 dan C(0) = 0
	if i == 0 {//base case yaitu jika tidak ada destinasi tersisa, maka skor = 0
		return 0
	}
	if memo[i][kap] != -1 {  // panggilan ke state yang sudah ada di memo langsung kembali tanpa uji.
		return memo[i][kap]//i dan kap ada di iteratif
	}
	//lewati atau ambil 0/1 knapsack
	var hasil int = cariMemoRekursif(items, jumlahRombongan, memo, i-1, kap) // rekursif 1
	var berat int = hitungBerat(items[i-1], jumlahRombongan)
	var nilai int = hitungNilai(items[i-1])

	if berat <= kap {  	//operasi dasar
		var ambil int = nilai + cariMemoRekursif(items, jumlahRombongan, memo, i-1, kap-berat) // rekursif 2 n=i && W=kap
		if ambil > hasil {
			hasil = ambil
		}
	}// dari hasil rekursif ini didapatlah 2^n lalu kita mencari perbandingan  mencari memo

	// Simpan hasil ke tabel memo agar tidak dihitung ulang
	memo[i][kap] = hasil
	return hasil
}

func solveRecursiveMemo(items []Destination, jumlahRombongan, anggaran int) AlgorithmResult {
	var mulai time.Time = time.Now()
	var n int = len(items)
	var W int = anggaran / satuanBiaya
	if W < 0 {
		W = 0
	}

	// Siapkan tabel memo[0..n][0..W] dengan nilai awal -1 (belum dihitung)
	var memo [][]int = make([][]int, n+1)
	var i int
	var j int
	for i = 0; i <= n; i++ {
		memo[i] = make([]int, W+1)//0 -> w + 1
		for j = 0; j <= W; j++ {
			memo[i][j] = -1
		}
	}

	// Mulai rekursi Top-Down dari masalah terbesar (n, W)
	var nilaiTerbaik int = cariMemoRekursif(items, jumlahRombongan, memo, n, W)

	// Rekonstruksi daftar destinasi terpilih
	var terpilih []Destination
	var kap int = W
	var totalBiaya int = 0
	for i = n; i > 0; i-- {
		var berat int = hitungBerat(items[i-1], jumlahRombongan)
		var nilai int = hitungNilai(items[i-1])
		var skorSaatIni int = cariMemoRekursif(items, jumlahRombongan, memo, i, kap)
		var skorLewati int = cariMemoRekursif(items, jumlahRombongan, memo, i-1, kap)
		if berat <= kap && skorSaatIni == nilai+cariMemoRekursif(items, jumlahRombongan, memo, i-1, kap-berat) && skorSaatIni != skorLewati {
			var item Destination = items[i-1]
			terpilih = append(terpilih, item)
			totalBiaya += item.Price * jumlahRombongan
			kap -= berat
		}
	}
	for i, j = 0, len(terpilih)-1; i < j; i, j = i+1, j-1 {
		terpilih[i], terpilih[j] = terpilih[j], terpilih[i]
	}

	var durasiUs float64 = float64(time.Since(mulai).Nanoseconds()) / 1000.0
	return AlgorithmResult{
		Algorithm:     "Rekursif (Top-Down Memoization)",
		SelectedItems: terpilih,
		TotalRating:   float64(nilaiTerbaik) / 10.0,
		TotalCost:     totalBiaya,
		DurationUs:    durasiUs,
		Complexity:    "O(n × W)",
	}
}
