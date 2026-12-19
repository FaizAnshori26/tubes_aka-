package main

// main.go — titik masuk program: muat data, daftarkan route, jalankan server.

import (
	"fmt"
	"net/http"
	"os"
)

func main() {
	muatDataAwal()
	fmt.Println("=== Server Optimasi Paket Wisata (Golang) ===")
	fmt.Printf("Sumber data: %s\n", sumberData)

	http.HandleFunc("/", handleIndex)
	http.HandleFunc("/api/destinations", handleDestinations)
	http.HandleFunc("/api/optimize", handleOptimize)
	http.HandleFunc("/api/benchmark", handleBenchmark)

	var port string = os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	fmt.Printf("Buka browser dan akses: http://localhost:%s\n", port)

	var err error = http.ListenAndServe(":"+port, nil)
	if err != nil {
		fmt.Println("Gagal menjalankan server:", err)
	}
}
