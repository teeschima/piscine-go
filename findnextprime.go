package piscine

// IsPrime checks if a number is prime.
// This helper function uses the 6k ± 1 optimization for efficiency.
func IsPrime(nb int) bool {
	if nb <= 1 {
		return false
	}
	if nb <= 3 {
		return true
	}
	if nb%2 == 0 || nb%3 == 0 {
		return false
	}
	for i := 5; i*i <= nb; i += 6 {
		if nb%i == 0 || nb%(i+2) == 0 {
			return false
		}
	}
	return true
}

// FindNextPrime returns the smallest prime number greater than or equal to nb.
// It increments nb until it finds a prime, using IsPrime for checks.
func FindNextPrime(nb int) int {
	if nb <= 2 {
		return 2
	}
	for {
		if IsPrime(nb) {
			return nb
		}
		nb++
	}
}
