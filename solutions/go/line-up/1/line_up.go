package lineup

import "fmt"

func Format(name string, number int) string {
	last := number % 10
	second_last := (number/10) % 10
	ending := "th"
	if second_last != 1 {
		if last == 1 {
			ending = "st"
		} else if last == 2 {
			ending = "nd"
		} else if last == 3 {
			ending = "rd"
		}
	}
	return fmt.Sprintf("%s, you are the %d%s customer we serve today. Thank you!", name, number, ending)
}
