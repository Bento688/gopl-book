package util

var pc [256]byte

func init() {
	for i := range pc {
		pc[i] = pc[i/2] + byte(i&1)
	}
}

func PopCount(x int64) int {
	var sb int
	for i := range 8 {
		sb += int(pc[byte(x>>(i*8))])	
	}
	return sb
}

func PopCountShift(x int64) int {
	// number seen so far
	var count int

	for i := range 64 {
		count += BoolToInt((x & (int64(1) << i)) != 0)
	}

	return count
}

func PopCountShiftVal(x int64) int {
	var count int

	for range 64 {
		count += int(x & 1)
		x >>= 1
	}

	return count
}

func BoolToInt(b bool) int {
	var i int

	if b {
		i = 1
	}

	return i
}

