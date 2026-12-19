package main

// model.go — semua struct (bentuk data) yang dipakai aplikasi.

// Destination menyimpan data satu tempat wisata.
type Destination struct {
	ID       int     `json:"id"`
	Name     string  `json:"name"`
	Category string  `json:"category"`
	City     string  `json:"city"`
	Price    int     `json:"price"`
	Rating   float64 `json:"rating"`
}

// OptimizeRequest adalah data input dari halaman web untuk menjalankan optimasi.
type OptimizeRequest struct {
	Algorithm     string `json:"algorithm"`
	InputSize     int    `json:"input_size"`
	GroupSize     int    `json:"group_size"`
	Budget        int    `json:"budget"`
	Trials        int    `json:"trials"`
	RecursiveMode string `json:"recursive_mode"`
}

// AlgorithmResult menyimpan hasil optimasi dan rata-rata waktu eksekusi (mikrodetik).
type AlgorithmResult struct {
	Algorithm     string        `json:"algorithm"`
	SelectedItems []Destination `json:"selected_items"`
	TotalRating   float64       `json:"total_rating"`
	TotalCost     int           `json:"total_cost"`
	DurationUs    float64       `json:"duration_us"`
	Complexity    string        `json:"complexity"`
	Note          string        `json:"note,omitempty"`
}

// OptimizeResponse adalah data output yang dikirim kembali ke web.
type OptimizeResponse struct {
	InputSize int               `json:"input_size"`
	GroupSize int               `json:"group_size"`
	Budget    int               `json:"budget"`
	Trials    int               `json:"trials"`
	Results   []AlgorithmResult `json:"results"`
}

// DestinationsResponse untuk mengirim daftar destinasi awal ke web.
type DestinationsResponse struct {
	Source       string        `json:"source"`
	Count        int           `json:"count"`
	Destinations []Destination `json:"destinations"`
}

// BenchmarkRequest adalah daftar ukuran input (n) untuk diuji sekaligus.
type BenchmarkRequest struct {
	Sizes         []int  `json:"sizes"`
	GroupSize     int    `json:"group_size"`
	Budget        int    `json:"budget"`
	Trials        int    `json:"trials"`
	RecursiveMode string `json:"recursive_mode"`
}

// BenchmarkPoint menyimpan hasil perbandingan waktu untuk satu nilai n.
type BenchmarkPoint struct {
	InputSize        int     `json:"input_size"`
	IterativeUs      float64 `json:"iterative_us"`
	RecursiveUs      float64 `json:"recursive_us"`
	IterativeRating  float64 `json:"iterative_rating"`
	RecursiveRating  float64 `json:"recursive_rating"`
	RecursiveSkipped bool    `json:"recursive_skipped"`
	Note             string  `json:"note,omitempty"`
}

// BenchmarkResponse adalah kumpulan titik hasil benchmark untuk grafik dan tabel.
type BenchmarkResponse struct {
	Points []BenchmarkPoint `json:"points"`
}
