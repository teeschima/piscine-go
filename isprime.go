package piscine

// IsPrime returns true if the number nb is a prime number.
// Otherwise, it returns false.
// Only positive numbers can be prime, and 1 is not considered prime.
func IsPrime(nb int) bool {
	// 1 is not prime by definition
	if nb <= 1 {
		return false
	}

	// 2 and 3 are prime numbers
	if nb <= 3 {
		return true
	}

	// Eliminate even numbers and multiples of 3 early for efficiency
	if nb%2 == 0 || nb%3 == 0 {
		return false
	}

	// Check divisors from 5 to sqrt(nb) using 6k ± 1 optimization
	// Any prime number > 3 can be written as 6k ± 1
	for i := 5; i*i <= nb; i += 6 {
		if nb%i == 0 || nb%(i+2) == 0 {
			return false
		}
	}

	// If no divisor found, nb is prime
	return true
}
