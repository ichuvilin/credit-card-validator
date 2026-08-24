package main

import (
	"reflect"
	"testing"
)

func TestDetectBank(t *testing.T) {
	banks := []Bank{
		{Name: "Lunar Bank", Prefix: "4000"},
		{Name: "Mars Credit Union", Prefix: "5000"},
	}

	t.Run("check existing bank", func(t *testing.T) {
		cardNumber := "4000123456789017"

		got := DetectBank(cardNumber, banks)
		want := &banks[0]

		if !reflect.DeepEqual(got, want) {
			t.Errorf("got %v want %v", got, want)
		}
	})
	t.Run("not exist bank", func(t *testing.T) {
		cardNumber := "6000123456789017"

		got := DetectBank(cardNumber, banks)

		if got != nil {
			t.Errorf("got %v but want null", got)
		}
	})
}

func TestLuhnCheck(t *testing.T) {
	t.Run("empty cardNumber", func(t *testing.T) {
		result := LuhnCheck("")

		if result {
			t.Errorf("want false but get true")
		}
	})
	t.Run("only digital in cardNumber", func(t *testing.T) {
		cardNumber := "4000123456789017"

		result := LuhnCheck(cardNumber)

		if !(result == true) {
			t.Errorf("unvalibale result")
		}
	})
	t.Run("cardNumber constaint letter", func(t *testing.T) {
		cardNumber := "4000123456789017B"

		result := LuhnCheck(cardNumber)

		if !(result == false) {
			t.Errorf("unvalibale result")
		}
	})
	t.Run("valid cardNumber", func(t *testing.T) {
		cardNumber := "4000123456789017"

		result := LuhnCheck(cardNumber)

		if !(result == true) {
			t.Errorf("unvalibale result")
		}
	})
	t.Run("invalid cardNumber", func(t *testing.T) {
		cardNumber := "1234567890123456"

		result := LuhnCheck(cardNumber)

		if !(result == false) {
			t.Errorf("unvalibale result")
		}
	})
}
