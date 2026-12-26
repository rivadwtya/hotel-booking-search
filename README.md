# Hotel Booking Search - Binary Search (Satu File)

## Isi project
- `main.go`: seluruh kode program (pembacaan dataset, Binary Search iteratif dan rekursif, benchmark, tabel, serta pembuatan grafik).
- `go.mod`: konfigurasi module Go.
- `data/hotel_bookings.csv`: tempat meletakkan dataset Hotel Booking Demand dari Kaggle.
- `results/`: tempat hasil benchmark dan grafik disimpan.

## Persiapan dataset
Project ZIP ini tidak menyertakan file CSV dataset. Letakkan file `hotel_bookings.csv` di dalam folder `data`, sehingga susunannya menjadi:

```text
HotelBookingSearch_SatuFile/
├── main.go
├── go.mod
├── README.md
├── data/
│   └── hotel_bookings.csv
└── results/
```

Dataset harus memiliki kolom `hotel`, `lead_time`, `arrival_date_year`, `arrival_date_month`, `arrival_date_day_of_month`, dan `is_canceled`.

## Menjalankan di VS Code
1. Ekstrak ZIP.
2. Buka folder `HotelBookingSearch_SatuFile` di Visual Studio Code.
3. Pastikan Go sudah terpasang.
4. Buka Terminal di VS Code.
5. Jalankan:

```bash
go run .
```

## Pengujian otomatis
Jalankan dari folder proyek:

```bash
go test ./...
```

Pengujian membandingkan hasil Binary Search iteratif dan rekursif dengan pencarian linear pada 105 kombinasi ukuran input dan rentang tanggal.

## Menggunakan program
- Menu 1: pencarian tanggal dengan Binary Search Iteratif.
- Menu 2: pencarian tanggal dengan Binary Search Rekursif.
- Menu 3: menguji beberapa ukuran input, menampilkan tabel running time, lalu menyimpan `results/comparison.csv` dan `results/comparison.svg`.
- Tanggal harus menggunakan format `YYYY-MM-DD`, misalnya `2016-07-01`.

## Catatan metodologi
Data yang diuji dipilih secara acak dengan seed tetap agar percobaan dapat diulang, lalu diurutkan berdasarkan `Arrival Date` sebelum Binary Search dijalankan. Waktu benchmark hanya mengukur proses pencarian batas bawah dan batas atas (tidak memasukkan proses pemilihan dan pengurutan data). Program melakukan warm-up untuk kedua algoritma, mengulang setiap pencarian 20.000 kali per trial, membalik urutan pengukuran antar-trial, dan menggunakan nilai median dari lima percobaan.

Kedua metode menggunakan Binary Search untuk mencari rentang tanggal:
- Iteratif: O(log n)
- Rekursif: O(log n)

Pencarian rentang menggunakan dua pencarian batas, tetapi kelas kompleksitas keseluruhannya tetap O(log n). Jika seluruh data hasil pencarian ikut dicetak/diproses, biaya tambahan bergantung pada jumlah hasil, yaitu O(k).
