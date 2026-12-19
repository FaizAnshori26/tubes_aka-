package main

// handler.go — penangan (handler) endpoint HTTP. Memanggil algoritma, tidak berisi logika algoritma.

import (
	"encoding/json"
	"net/http"
)

// handleIndex menampilkan halaman web utama.
func handleIndex(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "web/index.html")
}

// handleDestinations mengirim daftar destinasi awal ke web.
func handleDestinations(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var resp DestinationsResponse = DestinationsResponse{
		Source:       sumberData,
		Count:        len(daftarDestinasi),
		Destinations: daftarDestinasi,
	}
	json.NewEncoder(w).Encode(resp)
}

// handleOptimize menjalankan optimasi untuk satu ukuran input (iteratif dan/atau rekursif).
func handleOptimize(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Metode harus POST", http.StatusMethodNotAllowed)
		return
	}

	var req OptimizeRequest
	var err error = json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Format JSON tidak valid", http.StatusBadRequest)
		return
	}
	if req.InputSize < 1 {
		req.InputSize = 1
	}
	if req.GroupSize < 1 {
		req.GroupSize = 1
	}
	if req.Trials < 1 {
		req.Trials = 1
	}

	var items []Destination = siapkanDataset(req.InputSize)
	var hasil []AlgorithmResult

	var resIter AlgorithmResult = ukurRataRata(req.Trials, func() AlgorithmResult {
		return solveIterativeDP(items, req.GroupSize, req.Budget)
	})

	var resRec AlgorithmResult
	if req.RecursiveMode == "recursive_backtrack" {
		resRec = ukurRataRata(req.Trials, func() AlgorithmResult {
			return solveRecursiveBacktrack(items, req.GroupSize, req.Budget)
		})
	} else {
		resRec = ukurRataRata(req.Trials, func() AlgorithmResult {
			return solveRecursiveMemo(items, req.GroupSize, req.Budget)
		})
	}

	if req.Algorithm == "iterative" {
		hasil = append(hasil, resIter)
	} else if req.Algorithm == "recursive_memo" || req.Algorithm == "recursive_backtrack" {
		hasil = append(hasil, resRec)
	} else {
		hasil = append(hasil, resIter, resRec)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(OptimizeResponse{
		InputSize: req.InputSize,
		GroupSize: req.GroupSize,
		Budget:    req.Budget,
		Trials:    req.Trials,
		Results:   hasil,
	})
}

// handleBenchmark membandingkan waktu eksekusi untuk beberapa ukuran input sekaligus.
func handleBenchmark(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Metode harus POST", http.StatusMethodNotAllowed)
		return
	}

	var req BenchmarkRequest
	var err error = json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Format JSON tidak valid", http.StatusBadRequest)
		return
	}
	if req.GroupSize < 1 {
		req.GroupSize = 1
	}
	if req.Trials < 1 {
		req.Trials = 1
	}

	var titik []BenchmarkPoint
	var i int
	for i = 0; i < len(req.Sizes); i++ {
		var ukuran int = req.Sizes[i]
		if ukuran < 1 {
			continue
		}

		var items []Destination = siapkanDataset(ukuran)
		var hasilIteratif AlgorithmResult = ukurRataRata(req.Trials, func() AlgorithmResult {
			return solveIterativeDP(items, req.GroupSize, req.Budget)
		})

		var hasilRekursif AlgorithmResult
		if req.RecursiveMode == "recursive_backtrack" {
			hasilRekursif = ukurRataRata(req.Trials, func() AlgorithmResult {
				return solveRecursiveBacktrack(items, req.GroupSize, req.Budget)
			})
		} else {
			hasilRekursif = ukurRataRata(req.Trials, func() AlgorithmResult {
				return solveRecursiveMemo(items, req.GroupSize, req.Budget)
			})
		}

		titik = append(titik, BenchmarkPoint{
			InputSize:        ukuran,
			IterativeUs:      hasilIteratif.DurationUs,
			RecursiveUs:      hasilRekursif.DurationUs,
			IterativeRating:  hasilIteratif.TotalRating,
			RecursiveRating:  hasilRekursif.TotalRating,
			RecursiveSkipped: hasilRekursif.Note != "",
			Note:             hasilRekursif.Note,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(BenchmarkResponse{Points: titik})
}
