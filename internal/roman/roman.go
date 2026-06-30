package roman

import (
	"errors"
	"strings"
)

var ErrInvalidRoman = errors.New("invalid roman numeral")

var romanValues = map[byte]int{
	'I': 1,
	'V': 5,
	'X': 10,
	'L': 50,
	'C': 100,
	'D': 500,
	'M': 1000,
}

func ToArabic(input string) (int, error) {
	roman := strings.ToUpper(strings.TrimSpace(input))
	if roman == "" {
		return 0, ErrInvalidRoman
	}

	total := 0
	previous := 0
	repeats := 0
	var previousChar byte

	for i := len(roman) - 1; i >= 0; i-- {
		currentChar := roman[i]
		current, ok := romanValues[currentChar]
		if !ok {
			return 0, ErrInvalidRoman
		}

		if currentChar == previousChar {
			repeats++
		} else {
			repeats = 1
			previousChar = currentChar
		}

		if repeats > 3 || strings.ContainsRune("VLD", rune(currentChar)) && repeats > 1 {
			return 0, ErrInvalidRoman
		}

		if current < previous {
			if !isValidSubtraction(currentChar, roman[i+1]) {
				return 0, ErrInvalidRoman
			}
			total -= current
		} else {
			total += current
			previous = current
		}
	}

	if total <= 0 || total > 3999 {
		return 0, ErrInvalidRoman
	}

	return total, nil
}

func isValidSubtraction(current byte, next byte) bool {
	switch current {
	case 'I':
		return next == 'V' || next == 'X'
	case 'X':
		return next == 'L' || next == 'C'
	case 'C':
		return next == 'D' || next == 'M'
	default:
		return false
	}
}
