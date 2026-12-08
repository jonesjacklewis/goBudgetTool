package money

import (
	"fmt"
	"strconv"
	"strings"

	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

// Money represents a monetary value with a currency code.
type Money struct {
	ValueMinorUnits int64  `json:"value_minor_units"`
	CurrencyCode    string `json:"currency_code"`
}

func isDigits(s string) bool {
	if len(s) == 0 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// Parse parses a string representation of a monetary amount and returns a Money instance.
func Parse(amount string) (Money, error) {
	strippedAmount := strings.ReplaceAll(amount, "£", "")
	strippedAmount = strings.ReplaceAll(strippedAmount, ",", "")
	isNegative := strings.HasPrefix(strippedAmount, "-")

	strippedAmount = strings.ReplaceAll(strippedAmount, "-", "")

	parts := strings.Split(strippedAmount, ".")

	if len(parts) > 2 {
		return Money{}, fmt.Errorf("%s contains more than one '.'", amount)
	}

	poundPart := parts[0]

	if !isDigits(poundPart) {
		return Money{}, fmt.Errorf("%s can only include digits, £, ., and -", amount)
	}

	pencePart := "00"

	if len(parts) == 2 {
		pencePart = parts[1]
	}

	if !isDigits(pencePart) {
		return Money{}, fmt.Errorf("%s can only include digits, £, ., and -", amount)
	}

	if len(pencePart) > 2 {
		return Money{}, fmt.Errorf("%s contains too many digits after the decimal", amount)
	}

	if len(pencePart) == 1 {
		pencePart += "0"
	}

	poundInt, err := strconv.ParseInt(poundPart, 10, 64)

	if err != nil {
		return Money{}, fmt.Errorf("%s contains invalid digits", amount)
	}

	penceInt, err := strconv.ParseInt(pencePart, 10, 64)

	if err != nil {
		return Money{}, fmt.Errorf("%s contains invalid digits", amount)
	}

	minorValue := (poundInt * 100) + penceInt

	if isNegative {
		minorValue *= -1
	}

	return Money{
		ValueMinorUnits: minorValue,
		CurrencyCode:    "GBP",
	}, nil

}

// String returns the string representation of the Money instance in the format "£X.XX".
func (m Money) String() string {
	isNegative := m.ValueMinorUnits < 0
	absValue := m.ValueMinorUnits

	if isNegative {
		absValue = -absValue
	}

	p := message.NewPrinter(language.English)

	pence := absValue % 100

	absValue /= 100

	penceString := fmt.Sprintf("%02d", pence)
	poundString := p.Sprint(absValue)

	var sb strings.Builder

	if isNegative {
		sb.WriteString("-£")
	} else {
		sb.WriteString("£")
	}

	sb.WriteString(poundString)
	sb.WriteString(".")
	sb.WriteString(penceString)

	return sb.String()
}

// Add adds two Money instances with the same currency code and returns the result.
func (m Money) Add(other Money) (Money, error) {
	if m.CurrencyCode != other.CurrencyCode {
		return Money{}, fmt.Errorf("Cannot add %v and %v", m.CurrencyCode, other.CurrencyCode)
	}

	return Money{
		ValueMinorUnits: m.ValueMinorUnits + other.ValueMinorUnits,
		CurrencyCode:    m.CurrencyCode,
	}, nil
}

// Sub subtracts another Money instance from the current one, ensuring the same currency code.
func (m Money) Sub(other Money) (Money, error) {
	if m.CurrencyCode != other.CurrencyCode {
		return Money{}, fmt.Errorf("Cannot subtract %v and %v", m.CurrencyCode, other.CurrencyCode)
	}

	return Money{
		ValueMinorUnits: m.ValueMinorUnits - other.ValueMinorUnits,
		CurrencyCode:    m.CurrencyCode,
	}, nil
}
