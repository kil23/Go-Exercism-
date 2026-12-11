package raindrops

import "strconv"

func Convert(number int) string {
	//panic("Please implement the Convert function") s not divisible by 3, 5, or 7, the result should be the number as a string.
	result := ""
	if number % 3 == 0 {
		result += "Pling"
	}
	if number % 5 == 0 {
		result += "Plang"
	}

	if number % 7 == 0  {
		result += "Plong"
	}

	if result == "" {
		return strconv.Itoa(number)
	}

	return result
	
}
