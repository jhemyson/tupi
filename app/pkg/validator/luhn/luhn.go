// Package luhn implements the Luhn algorithm (mod-10 checksum)
// for validating numeric identifiers such as credit card numbers.
package luhn

// Validate checks whether the given number string passes the Luhn
// algorithm. Returns false for empty strings, strings with fewer
// than two digits, or strings containing non-digit characters.
func Validate(number string) bool {
	if len(number) < 2 {
		return false
	}

	sum := 0
	double := false

	for i := len(number) - 1; i >= 0; i-- {
		ch := number[i]
		if ch < '0' || ch > '9' {
			return false
		}

		digit := int(ch - '0')

		if double {
			digit *= 2
			if digit > 9 {
				digit -= 9
			}
		}

		sum += digit
		double = !double
	}

	return sum%10 == 0
}
