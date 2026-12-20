package util

// Number is every type the arithmetic helpers below accept.
type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
		~float32 | ~float64
}

// Abs returns the absolute value of n.
func Abs[T Number](n T) T {
	if n < 0 {
		return -n
	}
	return n
}

// Sum adds every element of xs.
func Sum[T Number](xs []T) T {
	var total T
	for _, x := range xs {
		total += x
	}
	return total
}

// Sign returns -1, 0 or 1.
func Sign[T Number](n T) int {
	switch {
	case n < 0:
		return -1
	case n > 0:
		return 1
	default:
		return 0
	}
}

// GCD returns the greatest common divisor of a and b.
func GCD(a, b int) int {
	a, b = Abs(a), Abs(b)
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// LCM returns the least common multiple of a and b.
func LCM(a, b int) int {
	if a == 0 || b == 0 {
		return 0
	}
	return Abs(a/GCD(a, b)) * Abs(b)
}

func MaxInt(a, b int) int {
	if a > b {
		return a
	} else {
		return b
	}
}
