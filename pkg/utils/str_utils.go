package utils

import (
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

func IsEmpty(str string) bool {
	return strings.TrimSpace(str) == ""
}

func IsNotEmpty(str string) bool {
	return !IsEmpty(str)
}

func Unaccent(input string) string {
	if IsEmpty(input) {
		return input
	}
	normalized := norm.NFD.String(input)

	var result strings.Builder

	for _, r := range normalized {
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		if unicode.Is(unicode.Cc, r) {
			continue
		}
		result.WriteRune(r)
	}

	return norm.NFC.String(result.String())
}

func StartsWithUnaccented(input, value string) bool {
	if IsEmpty(input) {
		return false
	}

	inputNormalized := strings.ToUpper(Unaccent(input))
	valueNormalized := strings.ToUpper(Unaccent(value))

	if inputNormalized == valueNormalized {
		return true
	}

	return strings.HasPrefix(inputNormalized, valueNormalized)
}

func EndsWithUnaccented(input, value string) bool {
	if IsEmpty(input) {
		return false
	}

	inputNormalized := strings.ToUpper(Unaccent(input))
	valueNormalized := strings.ToUpper(Unaccent(value))

	if inputNormalized == valueNormalized {
		return true
	}

	return strings.HasSuffix(inputNormalized, valueNormalized)
}
