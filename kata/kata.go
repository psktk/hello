package kata

import (
	"strconv"
	"strings"
)

func addString(s string) int {
	a := strings.Split(s, ",")
	var res int
	for _, j := range a {
		x, err := strconv.Atoi(j)
		if err == nil {
			res += x
		}
	}
	if s == "1" {
		return 1
	}
	return res
}

func Couple(s string) []string {
	result := []string{}
	// for i := 0; i < len(s); i += 2 {
	// 	if i+2 > len(s) {
	// 		result = append(result, s[i:]+"*")
	// 	} else {
	// 		result = append(result, s[i:i+2])
	// 	}
	// }
	for s += "*"; len(s) > 1; s = s[2:] {
		result = append(result, s[:2])
	}
	return result
}

func CoupleThai(s string) []string {
	result := []string{}
	for s := append([]rune(s), '*'); len(s) > 1; s = []rune(s[2:]) {
		result = append(result, string([]rune(s[:2])))
	}
	return result
}

func ValidateThaiID(s string) bool {
	digits := strings.Split(s, "")
	sum := 0
	for i := 0; i <= 11; i++ {
		n, err := strconv.Atoi(digits[i])
		if err != nil {
			panic(err)
		}
		sum += (13 - i) * n
	}
	x := sum % 11
	y := 11 - x
	z := y % 10
	return strconv.Itoa(z) == s[12:]
}
