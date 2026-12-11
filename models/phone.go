package models

import "strings"

// NormalizePhone deja un número boliviano en sus ocho dígitos, que es la forma
// en que se guarda y con la que se compara, sin importar cómo lo haya escrito
// el cliente: «+591 707 12345», «707-12345» o «70712345».
func NormalizePhone(value string) string {
	digits := onlyDigits(value)

	// El código de país solo sobra cuando hay más de un número local debajo:
	// un número de ocho dígitos se queda como está aunque empiece por 591.
	if len(digits) > 8 {
		digits = strings.TrimPrefix(digits, "591")
	}

	return digits
}

func onlyDigits(value string) string {
	return strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}

		return -1
	}, value)
}
