package main

import (
	"encoding/csv"
	"fmt"
	"math"
	"math/rand"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

type Booking struct {
	ArrivalDate time.Time
	Hotel       string
	LeadTime    int
	IsCanceled  int
	SourceRow   int
}

type BenchmarkResult struct {
	Size      int
	Iterative float64
	Recursive float64
}

func main() {
	fmt.Println("========================================")
	fmt.Println("     HOTEL BOOKING - BINARY SEARCH")
	fmt.Println("========================================")

	bookings, err := loadDataset("data/hotel_bookings.csv")
	if err != nil {
		fmt.Println("Gagal membaca dataset:", err)
		fmt.Println("Pastikan file hotel_bookings.csv berada di folder data.")
		waitEnter()
		return
	}

	sort.Slice(bookings, func(i, j int) bool {
		return bookings[i].ArrivalDate.Before(bookings[j].ArrivalDate)
	})

	fmt.Printf("Dataset berhasil dibaca: %d baris\n", len(bookings))

	for {
		fmt.Println("\nMENU UTAMA")
		fmt.Println("1. Cari tanggal menggunakan Binary Search Iteratif")
		fmt.Println("2. Cari tanggal menggunakan Binary Search Rekursif")
		fmt.Println("3. Bandingkan running time dan buat grafik")
		fmt.Println("4. Keluar")
		choice := readInt("Pilih menu: ")

		switch choice {
		case 1, 2:
			startDate, endDate, ok := readDateRange()
			if !ok {
				continue
			}
			size := readInt("Masukkan ukuran data yang ingin digunakan: ")
			if size < 1 || size > len(bookings) {
				fmt.Printf("Ukuran data harus antara 1 sampai %d.\n", len(bookings))
				continue
			}

			data := selectAndSortData(bookings, size)
			var first, last int
			start := time.Now()
			if choice == 1 {
				first, last = findRangeIterative(data, startDate, endDate)
			} else {
				first, last = findRangeRecursive(data, startDate, endDate)
			}
			elapsed := time.Since(start)

			if choice == 1 {
				fmt.Println("\nMetode: Binary Search Iteratif")
			} else {
				fmt.Println("\nMetode: Binary Search Rekursif")
			}
			fmt.Printf("Waktu pencarian: %d nanodetik\n", elapsed.Nanoseconds())
			printResults(data, first, last)

		case 3:
			startDate, endDate, ok := readDateRange()
			if !ok {
				continue
			}
			sizes := defaultSizes(len(bookings))
			fmt.Println("\nUkuran data yang akan diuji:", sizes)
			results := runBenchmark(bookings, sizes, startDate, endDate)
			printBenchmark(results)

			if err := os.MkdirAll("results", 0755); err != nil {
				fmt.Println("Gagal membuat folder results:", err)
				continue
			}
			if err := saveCSV(results, "results/comparison.csv"); err != nil {
				fmt.Println("Gagal menyimpan CSV:", err)
			} else {
				fmt.Println("Tabel hasil disimpan ke results/comparison.csv")
			}
			if err := saveSVG(results, "results/comparison.svg"); err != nil {
				fmt.Println("Gagal membuat grafik:", err)
			} else {
				fmt.Println("Grafik disimpan ke results/comparison.svg")
			}

		case 4:
			fmt.Println("Program selesai.")
			return
		default:
			fmt.Println("Pilihan tidak tersedia.")
		}
	}
}

func loadDataset(filename string) ([]Booking, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.FieldsPerRecord = -1
	rows, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(rows) < 2 {
		return nil, fmt.Errorf("dataset kosong atau hanya berisi header")
	}

	header := make(map[string]int)
	for i, name := range rows[0] {
		header[strings.TrimSpace(name)] = i
	}
	required := []string{
		"hotel", "lead_time", "arrival_date_year",
		"arrival_date_month", "arrival_date_day_of_month", "is_canceled",
	}
	for _, name := range required {
		if _, exists := header[name]; !exists {
			return nil, fmt.Errorf("kolom %q tidak ditemukan", name)
		}
	}

	bookings := make([]Booking, 0, len(rows)-1)
	for rowIndex, row := range rows[1:] {
		get := func(name string) string {
			index := header[name]
			if index >= len(row) {
				return ""
			}
			return strings.TrimSpace(row[index])
		}

		year, errYear := strconv.Atoi(get("arrival_date_year"))
		day, errDay := strconv.Atoi(get("arrival_date_day_of_month"))
		month, errMonth := time.Parse("January", get("arrival_date_month"))
		leadTime, errLead := strconv.Atoi(get("lead_time"))
		canceled, errCanceled := strconv.Atoi(get("is_canceled"))
		if errYear != nil || errDay != nil || errMonth != nil ||
			errLead != nil || errCanceled != nil {
			continue
		}

		date := time.Date(year, month.Month(), day, 0, 0, 0, 0, time.UTC)
		bookings = append(bookings, Booking{
			ArrivalDate: date,
			Hotel:       get("hotel"),
			LeadTime:    leadTime,
			IsCanceled:  canceled,
			SourceRow:   rowIndex + 2,
		})
	}
	return bookings, nil
}

func selectAndSortData(all []Booking, size int) []Booking {
	if size > len(all) {
		size = len(all)
	}
	random := rand.New(rand.NewSource(42))
	indices := random.Perm(len(all))
	selected := make([]Booking, size)
	for i := 0; i < size; i++ {
		selected[i] = all[indices[i]]
	}
	sort.Slice(selected, func(i, j int) bool {
		return selected[i].ArrivalDate.Before(selected[j].ArrivalDate)
	})
	return selected
}

// Mengembalikan indeks pertama dengan tanggal >= target.
func lowerBoundIterative(data []Booking, target time.Time) int {
	left, right := 0, len(data)
	for left < right {
		middle := left + (right-left)/2
		if data[middle].ArrivalDate.Before(target) {
			left = middle + 1
		} else {
			right = middle
		}
	}
	return left
}

// Mengembalikan indeks pertama dengan tanggal > target.
func upperBoundIterative(data []Booking, target time.Time) int {
	left, right := 0, len(data)
	for left < right {
		middle := left + (right-left)/2
		if !data[middle].ArrivalDate.After(target) {
			left = middle + 1
		} else {
			right = middle
		}
	}
	return left
}

func lowerBoundRecursive(data []Booking, target time.Time, left, right int) int {
	if left >= right {
		return left
	}
	middle := left + (right-left)/2
	if data[middle].ArrivalDate.Before(target) {
		return lowerBoundRecursive(data, target, middle+1, right)
	}
	return lowerBoundRecursive(data, target, left, middle)
}

func upperBoundRecursive(data []Booking, target time.Time, left, right int) int {
	if left >= right {
		return left
	}
	middle := left + (right-left)/2
	if !data[middle].ArrivalDate.After(target) {
		return upperBoundRecursive(data, target, middle+1, right)
	}
	return upperBoundRecursive(data, target, left, middle)
}

func findRangeIterative(data []Booking, startDate, endDate time.Time) (int, int) {
	first := lowerBoundIterative(data, startDate)
	last := upperBoundIterative(data, endDate)
	return first, last
}

func findRangeRecursive(data []Booking, startDate, endDate time.Time) (int, int) {
	first := lowerBoundRecursive(data, startDate, 0, len(data))
	last := upperBoundRecursive(data, endDate, 0, len(data))
	return first, last
}

func readDateRange() (time.Time, time.Time, bool) {
	fmt.Println("Masukkan tanggal dengan format YYYY-MM-DD.")
	startText := readText("Tanggal awal: ")
	endText := readText("Tanggal akhir: ")
	startDate, err1 := time.Parse("2006-01-02", startText)
	endDate, err2 := time.Parse("2006-01-02", endText)
	if err1 != nil || err2 != nil || endDate.Before(startDate) {
		fmt.Println("Tanggal tidak valid. Periksa format dan urutan tanggal.")
		return time.Time{}, time.Time{}, false
	}
	return startDate, endDate, true
}

func printResults(data []Booking, first, last int) {
	fmt.Printf("Jumlah data ditemukan: %d\n", last-first)
	if first == last {
		fmt.Println("Tidak ada data pada rentang tanggal tersebut.")
		return
	}
	fmt.Println("\nNo. | Arrival Date | Hotel | Lead Time | Canceled")
	limit := last
	if last-first > 20 {
		limit = first + 20
	}
	for i := first; i < limit; i++ {
		item := data[i]
		fmt.Printf("%d | %s | %s | %d | %d\n",
			i-first+1, item.ArrivalDate.Format("2006-01-02"),
			item.Hotel, item.LeadTime, item.IsCanceled)
	}
	if last-first > 20 {
		fmt.Printf("... dan %d data lainnya.\n", last-first-20)
	}
}

func defaultSizes(maximum int) []int {
	candidates := []int{1, 10, 20, 50, 100, 200, 500, 1000, 5000, 10000, 25000, 50000, 75000, 100000}
	sizes := make([]int, 0)
	for _, size := range candidates {
		if size <= maximum {
			sizes = append(sizes, size)
		}
	}
	if len(sizes) == 0 || sizes[len(sizes)-1] != maximum {
		sizes = append(sizes, maximum)
	}
	return sizes
}

const benchmarkRepetitions = 100000

var benchmarkSink int

func runBenchmark(all []Booking, sizes []int, startDate, endDate time.Time) []BenchmarkResult {
	results := make([]BenchmarkResult, 0, len(sizes))
	for _, size := range sizes {
		data := selectAndSortData(all, size)
		iterativeTimes := make([]float64, 5)
		recursiveTimes := make([]float64, 5)

		// Warm-up kedua algoritma sebelum pengukuran.
		var warmupChecksum int

		for repeat := 0; repeat < 1000; repeat++ {
			a, b := findRangeIterative(data, startDate, endDate)
			warmupChecksum += a + b

			a, b = findRangeRecursive(data, startDate, endDate)
			warmupChecksum += a + b
		}

		benchmarkSink = warmupChecksum

		// Urutan pengukuran dibalik setiap trial untuk mengurangi bias urutan.
		for trial := 0; trial < 5; trial++ {
			if trial%2 == 0 {
				iterativeTimes[trial] = measureIterative(data, startDate, endDate)
				recursiveTimes[trial] = measureRecursive(data, startDate, endDate)
			} else {
				recursiveTimes[trial] = measureRecursive(data, startDate, endDate)
				iterativeTimes[trial] = measureIterative(data, startDate, endDate)
			}
		}

		sort.Slice(iterativeTimes, func(i, j int) bool { return iterativeTimes[i] < iterativeTimes[j] })
		sort.Slice(recursiveTimes, func(i, j int) bool { return recursiveTimes[i] < recursiveTimes[j] })
		results = append(results, BenchmarkResult{
			Size:      size,
			Iterative: iterativeTimes[2],
			Recursive: recursiveTimes[2],
		})
		fmt.Printf("Selesai menguji ukuran data %d\n", size)
	}
	return results
}

func measureIterative(data []Booking, startDate, endDate time.Time) float64 {
	var checksum int
	start := time.Now()
	for repeat := 0; repeat < benchmarkRepetitions; repeat++ {
		a, b := findRangeIterative(data, startDate, endDate)
		checksum += a + b
	}
	elapsed := time.Since(start)
	benchmarkSink = checksum
	if elapsed.Nanoseconds() <= 0 {
		return 0
	}
	return float64(elapsed.Nanoseconds()) / float64(benchmarkRepetitions)
}

func measureRecursive(data []Booking, startDate, endDate time.Time) float64 {
	var checksum int
	start := time.Now()
	for repeat := 0; repeat < benchmarkRepetitions; repeat++ {
		a, b := findRangeRecursive(data, startDate, endDate)
		checksum += a + b
	}
	elapsed := time.Since(start)
	benchmarkSink = checksum
	if elapsed.Nanoseconds() <= 0 {
		return 0
	}
	return float64(elapsed.Nanoseconds()) / float64(benchmarkRepetitions)
}

func printBenchmark(results []BenchmarkResult) {
	fmt.Println("\nPERBANDINGAN RUNNING TIME (nanodetik per pencarian)")
	fmt.Println("Ukuran Data | Iteratif | Rekursif")
	for _, result := range results {
		fmt.Printf("%11d | %8.2f | %8.2f\n",
			result.Size, result.Iterative, result.Recursive)
	}
}

func saveCSV(results []BenchmarkResult, filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	if err := writer.Write([]string{"ukuran_data", "iteratif_ns", "rekursif_ns"}); err != nil {
		return err
	}
	for _, result := range results {
		if err := writer.Write([]string{
			strconv.Itoa(result.Size),
			strconv.FormatFloat(result.Iterative, 'f', 2, 64),
			strconv.FormatFloat(result.Recursive, 'f', 2, 64),
		}); err != nil {
			return err
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return err
	}
	return file.Sync()
}

func saveSVG(results []BenchmarkResult, filename string) error {
	if len(results) == 0 {
		return fmt.Errorf("tidak ada hasil benchmark")
	}
	const width, height = 900, 520
	const left, right, top, bottom = 90.0, 35.0, 45.0, 80.0
	plotWidth := float64(width) - left - right
	plotHeight := float64(height) - top - bottom
	maxTime := 1.0
	maxSize := float64(results[len(results)-1].Size)

	if maxSize < 1 {
		maxSize = 1
	}
	for _, result := range results {
		if result.Iterative > maxTime {
			maxTime = result.Iterative
		}
		if result.Recursive > maxTime {
			maxTime = result.Recursive
		}
	}
	maxTime *= 1.15
	// Mengubah ukuran data menjadi posisi X dengan skala logaritmik.
	x := func(size int) float64 {
		return left + (math.Log10(float64(size))/math.Log10(maxSize))*plotWidth
	}
	// Posisi Y tetap menggunakan skala linear.
	y := func(value float64) float64 {
		return top + plotHeight - (value/maxTime)*plotHeight
	}

	var svg strings.Builder

	svg.WriteString(fmt.Sprintf(
		`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`,
		width, height, width, height,
	))
	svg.WriteString(`<rect width="100%" height="100%" fill="white"/>`)
	svg.WriteString(
		`<text x="450" y="25" text-anchor="middle" font-size="19">Perbandingan Running Time Binary Search</text>`,
	)
	// Membuat garis horizontal dan label sumbu Y.
	for i := 0; i <= 5; i++ {
		value := maxTime * float64(i) / 5
		yy := y(value)
		svg.WriteString(fmt.Sprintf(
			`<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#dddddd"/>`,
			left, yy, float64(width)-right, yy,
		))
		svg.WriteString(fmt.Sprintf(
			`<text x="%.1f" y="%.1f" text-anchor="end" font-size="11">%.0f</text>`,
			left-10, yy+4, value,
		))
	}
	// Membuat garis sumbu X dan Y.
	svg.WriteString(fmt.Sprintf(
		`<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="black"/>`,
		left, top, left, top+plotHeight,
	))
	svg.WriteString(fmt.Sprintf(
		`<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="black"/>`,
		left, top+plotHeight, float64(width)-right, top+plotHeight,
	))
	// Membuat label sumbu X menggunakan skala logaritmik.
	for tick := 1; float64(tick) <= maxSize; {
		xx := x(tick)
		svg.WriteString(fmt.Sprintf(
			`<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#eeeeee"/>`,
			xx, top, xx, top+plotHeight,
		))
		svg.WriteString(fmt.Sprintf(
			`<text x="%.1f" y="%.1f" text-anchor="middle" font-size="10">%d</text>`,
			xx, top+plotHeight+18, tick,
		))
		if tick > 100000 {
			break
		}
		tick *= 10
	}
	svg.WriteString(
		`<text x="450" y="495" text-anchor="middle" font-size="13">Ukuran Data (n) - Skala Logaritmik</text>`,
	)
	svg.WriteString(
		`<text x="20" y="260" transform="rotate(-90 20 260)" text-anchor="middle" font-size="13">Waktu (nanodetik)</text>`,
	)

	// Menentukan titik untuk kedua garis algoritma.
	var iterativePoints, recursivePoints []string

	for _, result := range results {
		xx := x(result.Size)
		iterativePoints = append(
			iterativePoints,
			fmt.Sprintf("%.1f,%.1f", xx, y(result.Iterative)),
		)
		recursivePoints = append(
			recursivePoints,
			fmt.Sprintf("%.1f,%.1f", xx, y(result.Recursive)),
		)
	}
	// Menggambar garis Binary Search Iteratif.
	svg.WriteString(fmt.Sprintf(
		`<polyline points="%s" fill="none" stroke="#1769aa" stroke-width="2.5"/>`,
		strings.Join(iterativePoints, " "),
	))
	// Menggambar garis Binary Search Rekursif.
	svg.WriteString(fmt.Sprintf(
		`<polyline points="%s" fill="none" stroke="#d35400" stroke-width="2.5"/>`,
		strings.Join(recursivePoints, " "),
	))
	// Membuat legenda grafik.
	svg.WriteString(
		`<line x1="610" y1="55" x2="645" y2="55" stroke="#1769aa" stroke-width="3"/>`,
	)
	svg.WriteString(
		`<text x="652" y="59" font-size="12">Iteratif</text>`,
	)
	svg.WriteString(
		`<line x1="730" y1="55" x2="765" y2="55" stroke="#d35400" stroke-width="3"/>`,
	)
	svg.WriteString(
		`<text x="772" y="59" font-size="12">Rekursif</text>`,
	)
	svg.WriteString(`</svg>`)
	return os.WriteFile(filename, []byte(svg.String()), 0644)
}

func readText(prompt string) string {
	fmt.Print(prompt)
	var value string
	fmt.Scanln(&value)
	return strings.TrimSpace(value)
}

func readInt(prompt string) int {
	for {
		text := readText(prompt)
		value, err := strconv.Atoi(text)
		if err == nil {
			return value
		}
		fmt.Println("Masukkan angka yang valid.")
	}
}

func waitEnter() {
	fmt.Println("Tekan Enter untuk keluar.")
	fmt.Scanln()
}
