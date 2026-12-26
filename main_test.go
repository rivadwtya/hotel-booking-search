package main

import (
	"testing"
	"time"
)

func mustDate(t *testing.T, value string) time.Time {
	t.Helper()
	date, err := time.Parse("2006-01-02", value)
	if err != nil {
		t.Fatal(err)
	}
	return date
}

func linearRange(data []Booking, startDate, endDate time.Time) (int, int) {
	first, last := len(data), len(data)
	found := false
	for i := range data {
		if !data[i].ArrivalDate.Before(startDate) && !data[i].ArrivalDate.After(endDate) {
			if !found {
				first = i
				found = true
			}
			last = i + 1
		}
	}
	if !found {
		// Batas penyisipan yang benar untuk rentang tanpa hasil.
		first = lowerBoundIterative(data, startDate)
		last = first
	}
	return first, last
}

func TestBinarySearchRangeAgainstLinear(t *testing.T) {
	bookings, err := loadDataset("data/hotel_bookings.csv")
	if err != nil {
		t.Fatalf("gagal memuat dataset: %v", err)
	}
	sizes := defaultSizes(len(bookings))
	ranges := [][2]string{
		{"2016-07-01", "2016-07-31"},
		{"2015-07-01", "2015-07-01"},
		{"2017-08-31", "2017-08-31"},
		{"2014-01-01", "2014-12-31"},
		{"2018-01-01", "2018-02-01"},
		{"2015-01-01", "2017-12-31"},
		{"2016-02-29", "2016-03-05"},
	}

	total := 0
	for _, size := range sizes {
		data := selectAndSortData(bookings, size)
		for _, dateRange := range ranges {
			startDate := mustDate(t, dateRange[0])
			endDate := mustDate(t, dateRange[1])
			wantFirst, wantLast := linearRange(data, startDate, endDate)
			gotFirst, gotLast := findRangeIterative(data, startDate, endDate)
			if gotFirst != wantFirst || gotLast != wantLast {
				t.Errorf("iteratif n=%d range=%s..%s: dapat [%d,%d), ingin [%d,%d)",
					size, dateRange[0], dateRange[1], gotFirst, gotLast, wantFirst, wantLast)
			}
			gotFirst, gotLast = findRangeRecursive(data, startDate, endDate)
			if gotFirst != wantFirst || gotLast != wantLast {
				t.Errorf("rekursif n=%d range=%s..%s: dapat [%d,%d), ingin [%d,%d)",
					size, dateRange[0], dateRange[1], gotFirst, gotLast, wantFirst, wantLast)
			}
			total++
		}
	}
	if total != 105 {
		t.Fatalf("jumlah kasus uji = %d, seharusnya 105", total)
	}
}

func TestEmptyData(t *testing.T) {
	startDate := mustDate(t, "2016-01-01")
	endDate := mustDate(t, "2016-12-31")
	data := []Booking{}
	first, last := findRangeIterative(data, startDate, endDate)
	if first != 0 || last != 0 {
		t.Fatalf("iteratif data kosong menghasilkan [%d,%d), ingin [0,0)", first, last)
	}
	first, last = findRangeRecursive(data, startDate, endDate)
	if first != 0 || last != 0 {
		t.Fatalf("rekursif data kosong menghasilkan [%d,%d), ingin [0,0)", first, last)
	}
}
