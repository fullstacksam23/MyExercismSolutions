package largestseriesproduct

import "errors"

func LargestSeriesProduct(digits string, span int) (int64, error) {
	var (
		result int64
		prod int64
	) 

	if span > len(digits) {
		return result, errors.New("span must not exceed string length")
	}
	if span < 0 {
		return result, errors.New("span must not be negative")
	}
	for i := span-1; i < len(digits); i++ {
		prod = 1
		for j := i; j > i-span; j-- {
			ch := digits[j]
			if ch < '0' || ch > '9'{
				return result, errors.New("digits input must only contain digits")
			}
			prod *= int64(digits[j]-'0')
		}
		result = max(result, prod)
	}
	return result, nil
}
