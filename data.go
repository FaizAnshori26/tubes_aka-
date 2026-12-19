package main

// data.go — memuat dan menyiapkan dataset destinasi (CSV / data sampel).

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"strings"
)

var daftarDestinasi []Destination
var sumberData string = "Data Sampel Bawaan (Indonesia Tourism Destination Dataset)"

func muatDataAwal() {
	var hasilCSV []Destination
	var err error
	hasilCSV, err = bacaFileCSV("tourism_with_id.csv")
	if err == nil && len(hasilCSV) > 0 {
		daftarDestinasi = hasilCSV
		sumberData = fmt.Sprintf("tourism_with_id.csv (%d destinasi)", len(hasilCSV))
		return
	}

	daftarDestinasi = []Destination{
		{ID: 11, Name: "Pulau Bidadari", Category: "Bahari", City: "Jakarta", Price: 5000, Rating: 4.6},
		{ID: 80, Name: "Plaza Indonesia", Category: "Pusat Perbelanjaan", City: "Jakarta", Price: 0, Rating: 4.7},
		{ID: 126, Name: "Pantai Goa Cemara", Category: "Bahari", City: "Yogyakarta", Price: 4000, Rating: 4.3},
		{ID: 189, Name: "Pantai Nguluran", Category: "Bahari", City: "Yogyakarta", Price: 10000, Rating: 4.1},
		{ID: 211, Name: "Gunung Tangkuban Perahu", Category: "Cagar Alam", City: "Bandung", Price: 30000, Rating: 4.5},
		{ID: 212, Name: "Jalan Braga", Category: "Budaya", City: "Bandung", Price: 0, Rating: 4.7},
		{ID: 213, Name: "Gedung Sate", Category: "Budaya", City: "Bandung", Price: 5000, Rating: 4.6},
		{ID: 214, Name: "Trans Studio Bandung", Category: "Taman Hiburan", City: "Bandung", Price: 280000, Rating: 4.5},
		{ID: 215, Name: "Taman Hutan Raya Ir. H. Djuanda", Category: "Cagar Alam", City: "Bandung", Price: 15000, Rating: 4.5},
		{ID: 216, Name: "Farm House Susu Lembang", Category: "Taman Hiburan", City: "Bandung", Price: 30000, Rating: 4.4},
		{ID: 290, Name: "Museum Pendidikan Nasional", Category: "Budaya", City: "Bandung", Price: 5000, Rating: 4.6},
	}
}

func bacaFileCSV(namaFile string) ([]Destination, error) {
	var file *os.File
	var err error
	file, err = os.Open(namaFile)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var pembaca *csv.Reader = csv.NewReader(file)
	var semuaBaris [][]string
	semuaBaris, err = pembaca.ReadAll()
	if err != nil || len(semuaBaris) < 2 {
		return nil, err
	}

	var header []string = semuaBaris[0]
	var posisi map[string]int = make(map[string]int)
	var i int
	for i = 0; i < len(header); i++ {
		posisi[strings.TrimSpace(header[i])] = i
	}

	var hasil []Destination
	for i = 1; i < len(semuaBaris); i++ {
		var baris []string = semuaBaris[i]
		var nama string = ambilKolom(baris, posisi, "Place_Name")
		if nama == "" {
			continue
		}

		var id int
		var harga int
		var rating float64
		id, _ = strconv.Atoi(ambilKolom(baris, posisi, "Place_Id"))
		harga, _ = strconv.Atoi(ambilKolom(baris, posisi, "Price"))
		rating, _ = strconv.ParseFloat(ambilKolom(baris, posisi, "Rating"), 64)

		hasil = append(hasil, Destination{
			ID:       id,
			Name:     nama,
			Category: ambilKolom(baris, posisi, "Category"),
			City:     ambilKolom(baris, posisi, "City"),
			Price:    harga,
			Rating:   rating,
		})
	}
	return hasil, nil
}

func ambilKolom(baris []string, posisi map[string]int, namaKolom string) string {
	var idx int
	var ada bool
	idx, ada = posisi[namaKolom]
	if !ada || idx >= len(baris) {
		return ""
	}
	return strings.TrimSpace(baris[idx])
}

func siapkanDataset(n int) []Destination {
	if n <= 0 {
		return []Destination{}
	}

	var hasil []Destination = make([]Destination, n)
	var jumlahAwal int = len(daftarDestinasi)
	var i int
	for i = 0; i < n; i++ {
		var data Destination = daftarDestinasi[i%jumlahAwal]
		if i >= jumlahAwal {
			data.Name = fmt.Sprintf("%s #%d", data.Name, (i/jumlahAwal)+1)
		}
		hasil[i] = data
	}
	return hasil
}
