package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"
)

type Flight struct {
	Airline     string
	FlightNo    string
	Origin      string
	Destination string
	Delay       int
	Distance    int
}

type Result struct {
	N         int
	Iterative float64
	Recursive float64
}

// Membaca kolom yang diperlukan dari flights.csv.
func loadCSV(path string) ([]Flight, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.FieldsPerRecord = -1
	header, err := reader.Read()
	if err != nil {
		return nil, err
	}
	index := make(map[string]int)
	for i := 0; i < len(header); i++ {
		index[strings.ToUpper(strings.TrimSpace(header[i]))] = i
	}
	columns := []string{"AIRLINE", "FLIGHT_NUMBER", "ORIGIN_AIRPORT", "DESTINATION_AIRPORT", "ARRIVAL_DELAY", "DISTANCE"}
	for _, column := range columns {
		if _, ok := index[column]; !ok {
			return nil, fmt.Errorf("kolom %s tidak ditemukan", column)
		}
	}
	data := []Flight{}
	for {
		row, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		if len(row) < len(header) {
			continue
		}
		delay, err1 := strconv.Atoi(strings.TrimSpace(row[index["ARRIVAL_DELAY"]]))
		distance, err2 := strconv.Atoi(strings.TrimSpace(row[index["DISTANCE"]]))
		if err1 != nil || err2 != nil {
			continue
		}
		flight := Flight{
			Airline: row[index["AIRLINE"]], FlightNo: row[index["FLIGHT_NUMBER"]],
			Origin: row[index["ORIGIN_AIRPORT"]], Destination: row[index["DESTINATION_AIRPORT"]],
			Delay: delay, Distance: distance,
		}
		data = append(data, flight)
	}
	return data, nil
}

// Pembanding utama delay, lalu distance jika delay sama.
func less(a Flight, b Flight) bool {
	if a.Delay == b.Delay {
		return a.Distance < b.Distance
	}
	return a.Delay < b.Delay
}

// Menggabungkan dua bagian yang sudah terurut.
func merge(a []Flight, left int, mid int, right int, temp []Flight) {
	i := left
	j := mid + 1
	k := left
	for i <= mid && j <= right {
		if !less(a[j], a[i]) {
			temp[k] = a[i]
			i++
		} else {
			temp[k] = a[j]
			j++
		}
		k++
	}
	for i <= mid {
		temp[k] = a[i]
		i++
		k++
	}
	for j <= right {
		temp[k] = a[j]
		j++
		k++
	}
	for k = left; k <= right; k++ {
		a[k] = temp[k]
	}
}

func recursivePart(a []Flight, left int, right int, temp []Flight) {
	if left >= right {
		return
	}
	mid := (left + right) / 2
	recursivePart(a, left, mid, temp)
	recursivePart(a, mid+1, right, temp)
	merge(a, left, mid, right, temp)
}

func mergeSortRecursive(a []Flight) {
	temp := make([]Flight, len(a))
	recursivePart(a, 0, len(a)-1, temp)
}

func mergeSortIterative(a []Flight) {
	n := len(a)
	temp := make([]Flight, n)
	for width := 1; width < n; width = width * 2 {
		for left := 0; left < n; left = left + 2*width {
			mid := left + width - 1
			right := left + 2*width - 1
			if mid >= n {
				mid = n - 1
			}
			if right >= n {
				right = n - 1
			}
			if mid < right {
				merge(a, left, mid, right, temp)
			}
		}
	}
}

func copyData(data []Flight, n int) []Flight {
	result := make([]Flight, n)
	copy(result, data[:n])
	return result
}

func printFlights(data []Flight) {
	limit := len(data)
	if limit > 10 {
		limit = 10
	}
	fmt.Println("10 data pertama (atau seluruh data jika kurang dari 10):")
	fmt.Printf("%-10s %-10s %-10s %-10s %-10s %-10s\n", "Airline", "Flight", "Origin", "Dest", "Delay", "Distance")
	for i := 0; i < limit; i++ {
		f := data[i]
		fmt.Printf("%-10s %-10s %-10s %-10s %-10d %-10d\n", f.Airline, f.FlightNo, f.Origin, f.Destination, f.Delay, f.Distance)
	}
}

func readSize(data []Flight) int {
	var n int
	fmt.Printf("Masukkan ukuran input (1-%d): ", len(data))
	_, err := fmt.Scanln(&n)
	if err != nil || n < 1 || n > len(data) {
		fmt.Println("Ukuran input tidak valid.")
		return 0
	}
	return n
}

// Salinan data dibuat sebelum timer dimulai.
// Rata-rata dari 5 percobaan untuk setiap algoritma.
func pengujianRunningTime(data []Flight, sizes []int) []Result {
	results := []Result{}
	for _, n := range sizes {
		if n > len(data) {
			continue
		}
		var totalIter float64
		var totalRec float64
		for repeat := 0; repeat < 5; repeat++ {
			a := copyData(data, n)
			start := time.Now()
			mergeSortIterative(a)
			totalIter += float64(time.Since(start).Nanoseconds()) / 1000000
			b := copyData(data, n)
			start = time.Now()
			mergeSortRecursive(b)
			totalRec += float64(time.Since(start).Nanoseconds()) / 1000000
		}
		results = append(results, Result{n, totalIter / 5, totalRec / 5})
	}
	return results
}

func printTable(results []Result) {
	fmt.Println("\nInput Size | Iteratif (ms) | Rekursif (ms)")
	for _, r := range results {
		fmt.Printf("%-10d | %13.6f | %13.6f\n", r.N, r.Iterative, r.Recursive)
	}
}

// Grafik batang horizontal, skala yang sama untuk semua hasil.
func printGraph(results []Result) {
	maxTime := 0.0
	for _, r := range results {
		if r.Iterative > maxTime {
			maxTime = r.Iterative
		}
		if r.Recursive > maxTime {
			maxTime = r.Recursive
		}
	}
	if maxTime == 0 {
		fmt.Println("Waktu terlalu kecil untuk divisualisasikan.")
		return
	}
	fmt.Println("\nGrafik running time (skala relatif, ms)")
	for _, r := range results {
		iterLength := int(r.Iterative / maxTime * 40)
		recLength := int(r.Recursive / maxTime * 40)
		if iterLength == 0 && r.Iterative > 0 {
			iterLength = 1
		}
		if recLength == 0 && r.Recursive > 0 {
			recLength = 1
		}
		fmt.Printf("n=%-6d I |%s %.6f ms\n", r.N, strings.Repeat("#", iterLength), r.Iterative)
		fmt.Printf("         R |%s %.6f ms\n", strings.Repeat("=", recLength), r.Recursive)
	}
}

func main() {
	data, err := loadCSV("flights.csv")
	if err != nil {
		fmt.Println("Gagal membaca dataset:", err)
		return
	}
	if len(data) == 0 {
		fmt.Println("Tidak ada data valid.")
		return
	}
	fmt.Println("Jumlah data valid:", len(data))
	var results []Result
	for {
		fmt.Println("\n===== TUBES AKA - MERGE SORT =====")
		fmt.Println("1. Merge Sort Iteratif")
		fmt.Println("2. Merge Sort Rekursif")
		fmt.Println("3. Pengujian Running Time")
		fmt.Println("4. Grafik Running Time")
		fmt.Println("0. Keluar")
		fmt.Print("Pilih menu: ")
		var choice int
		if _, err := fmt.Scanln(&choice); err != nil {
			fmt.Println("Pilihan tidak valid.")
			continue
		}
		switch choice {
		case 1, 2:
			n := readSize(data)
			if n == 0 {
				continue
			}
			a := copyData(data, n)
			start := time.Now()
			if choice == 1 {
				mergeSortIterative(a)
			} else {
				mergeSortRecursive(a)
			}
			elapsed := time.Since(start)
			fmt.Println("Running time:", float64(elapsed.Nanoseconds())/1000000, "ms")
			printFlights(a)
		case 3:
			var jumlah int
			fmt.Print("Masukkan jumlah ukuran input: ")
			_, err := fmt.Scanln(&jumlah)
			if err != nil || jumlah < 1 {
				fmt.Println("Jumlah ukuran input tidak valid.")
				continue
			}

			sizes := make([]int, jumlah)
			for i := 0; i < jumlah; i++ {
				fmt.Printf("\nInput N ke-%d\n", i+1)
				n := readSize(data)
				if n == 0 {
					i--
					continue
				}
				sizes[i] = n
			}

			results = pengujianRunningTime(data, sizes)
			printTable(results)
		case 4:
			if len(results) == 0 {
				fmt.Println("Jalankan pengujian running time pada menu 3 terlebih dahulu.")
			} else {
				printGraph(results)
			}
		case 0:
			return
		default:
			fmt.Println("Pilihan tidak valid.")
		}
	}
}
