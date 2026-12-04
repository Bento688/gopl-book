package util

import "testing"

var result int

func BenchmarkPopCount(b *testing.B) {
	var count int

	for i := 0; i < b.N; i++ {
		count = PopCount(int64(i))
	}

	result = count
}

func BenchmarkPopCountShift(b *testing.B) {
	var count int

	for i := 0; i < b.N; i++ {
		count = PopCountShift(int64(i))
	}

	result = count
}

func BenchmarkPopCountShiftVal(b *testing.B) {
	var count int

	for i := 0; i < b.N; i++ {
		count = PopCountShiftVal(int64(i))
	}

	result = count
}

func BenchmarkPopCountRightMost(b *testing.B) {
	var count int

	for i := 0; i < b.N; i++ {
		count = PopCountShiftRightMost(int64(i))
	}

	result = count
}
