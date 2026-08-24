package main

import (
	"fmt"
	"strconv"
	"strings"
)

type Bank struct {
	Name   string
	Prefix string
}

func DetectBank(cardNumber string, banks []Bank) *Bank {
	for _, bank := range banks {
		if strings.HasPrefix(cardNumber, bank.Prefix) {
			return &bank
		}
	}
	return nil
}

func LuhnCheck(cardNumber string) bool {
	if cardNumber == "" {
		return false
	}
	sum := 0
	double := false
	for i := len(cardNumber) - 1; i >= 0; i-- {
		digit := int(cardNumber[i] - '0')
		if !(digit >= 0 && digit <= 9) {
			return false
		}
		currentDigit := digit
		if double {
			currentDigit += digit
			if currentDigit > 9 {
				currentDigit -= 9
			}
		}
		sum += currentDigit
		double = !double
	}
	return sum%10 == 0
}

func main() {
	banks := []Bank{
		{Name: "Lunar Bank", Prefix: "4000"}, {Name: "Mars Credit Union", Prefix: "5000"}, {Name: "Venus Express", Prefix: "6000"},
	}
	cardNumber := "4000123456789017"
	luhnResult := LuhnCheck(cardNumber)
	fmt.Println("Валиден по Луне: " + strconv.FormatBool(luhnResult))
	bank := DetectBank(cardNumber, banks)
	bankName := "не определён"
	if bank != nil {
		bankName = bank.Name
	}
	fmt.Println("Банк: " + bankName)
}
