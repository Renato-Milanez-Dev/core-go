package utils

import (
	"regexp"
	"strconv"
	"strings"
)

func RemoveNonDigits(s string) string {
	reg := regexp.MustCompile("[^0-9]+")
	return reg.ReplaceAllString(s, "")
}

func IsCPF(cpf string) bool {
	cpf = RemoveNonDigits(cpf)
	if len(cpf) != 11 {
		return false
	}
	if strings.Repeat(string(cpf[0]), 11) == cpf {
		return false
	}

	for i := 9; i < 11; i++ {
		sum := 0
		for j := 0; j < i; j++ {
			num, _ := strconv.Atoi(string(cpf[j]))
			sum += num * (i + 1 - j)
		}
		rem := (sum * 10) % 11
		if rem == 10 {
			rem = 0
		}
		digit, _ := strconv.Atoi(string(cpf[i]))
		if rem != digit {
			return false
		}
	}
	return true
}

func IsCNPJ(cnpj string) bool {
	cnpj = RemoveNonDigits(cnpj)
	if len(cnpj) != 14 {
		return false
	}
	if strings.Repeat(string(cnpj[0]), 14) == cnpj {
		return false
	}

	tamanhos := []int{12, 13}
	algoritmos := []int{5, 6}

	for k, tamanho := range tamanhos {
		sum := 0
		pos := algoritmos[k]
		for i := 0; i < tamanho; i++ {
			num, _ := strconv.Atoi(string(cnpj[i]))
			sum += num * pos
			pos--
			if pos < 2 {
				pos = 9
			}
		}
		rem := sum % 11
		if rem < 2 {
			rem = 0
		} else {
			rem = 11 - rem
		}
		digit, _ := strconv.Atoi(string(cnpj[tamanho]))
		if digit != rem {
			return false
		}
	}
	return true
}
