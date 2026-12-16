package nthprime

import "errors"

// Nth returns the nth prime number. An error must be returned if the nth prime number can't be calculated ('n' is equal or less than zero)
func Nth(n int) (int, error) {
	res := 0
	if n < 1 {
		return res, errors.New("there is no zeroth prime")
	}
	curr := 1
	for {
		curr += 1
		prime := true
		for i := 2; i < curr; i++ {
			if curr % i == 0 {
				prime = false
				break
			}
		}
		if prime{
			n -= 1
			if n == 0 {
				return curr, nil
			}
		}
	}
}
