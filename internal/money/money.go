package money

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

type Money struct {
	ValueMinorUnits int64  `json:"value_minor_units"`
	CurrencyCode    string `json:"currency_code"`
}

func isWhole(x float64) bool {
	if math.IsNaN(x) || math.IsInf(x, 0) {
		return false
	}
	return math.Trunc(x) == x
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

func ParseOld(amount string) (*Money, error) {

	strippedAmount := amount

	if strings.HasPrefix(amount, "£") {
		strippedAmount = strings.Replace(amount, "£", "", 1)
	}

	if strings.Contains(strippedAmount, "£") {
		return nil, fmt.Errorf("%s contains too many £ signs", amount)
	}

	strippedAmount = strings.ReplaceAll(strippedAmount, ",", "")

	floatAmountMajor, err := strconv.ParseFloat(strippedAmount, 64)

	if err != nil {
		return nil, err
	}

	floatAmountMinor := floatAmountMajor * 100

	if !isWhole(floatAmountMinor) {
		return nil, fmt.Errorf("%s does not contain a whole number of pence", amount)
	}

	intAmount := int64(floatAmountMinor)

	return &Money{
		ValueMinorUnits: intAmount,
		CurrencyCode:    "GBP",
	}, nil
}

func Parse(amount string) (*Money, error) {
	strippedAmount := strings.ReplaceAll(amount, "£", "")
	strippedAmount = strings.ReplaceAll(strippedAmount, ",", "")
	isNegative := strings.HasPrefix(strippedAmount, "-")

	strippedAmount = strings.ReplaceAll(strippedAmount, "-", "")

	parts := strings.Split(strippedAmount, ".")

	if len(parts) > 2 {
		return nil, fmt.Errorf("%s contains more than one '.'", amount)
	}

	poundPart := parts[0]

	if !isDigits(poundPart) {
		return nil, fmt.Errorf("%s can only include digits, £, ., and -", amount)
	}

	pencePart := "00"

	if len(parts) == 2 {
		pencePart = parts[1]
	}

	if !isDigits(pencePart) {
		return nil, fmt.Errorf("%s can only include digits, £, ., and -", amount)
	}

	if len(pencePart) > 2 {
		return nil, fmt.Errorf("%s contains too many digits after the decimal", amount)
	}

	if len(pencePart) == 1 {
		pencePart += "0"
	}

	poundInt, err := strconv.ParseInt(poundPart, 10, 64)

	if err != nil {
		return nil, fmt.Errorf("%s contains invalid digits", amount)
	}

	penceInt, err := strconv.ParseInt(pencePart, 10, 64)

	if err != nil {
		return nil, fmt.Errorf("%s contains invalid digits", amount)
	}

	minorValue := (poundInt * 100) + penceInt

	if isNegative {
		minorValue *= -1
	}

	return &Money{
		ValueMinorUnits: minorValue,
		CurrencyCode:    "GBP",
	}, nil

}

func (m Money) String() string {

	isNegative := m.ValueMinorUnits < 0

	absValue := math.Abs(float64(m.ValueMinorUnits))

	floatAmountMinor := float64(absValue)
	floatAmountMajor := floatAmountMinor / float64(100)

	p := message.NewPrinter(language.English)

	stringAmount := p.Sprint(floatAmountMajor)

	if isNegative {
		return "-£" + stringAmount
	}

	return "£" + stringAmount
}

func (m Money) Add(other Money) (*Money, error) {
	if m.CurrencyCode != other.CurrencyCode {
		return nil, fmt.Errorf("Cannot add %v and %v", m.CurrencyCode, other.CurrencyCode)
	}

	return &Money{
		ValueMinorUnits: m.ValueMinorUnits + other.ValueMinorUnits,
		CurrencyCode:    m.CurrencyCode,
	}, nil
}

func (m Money) Sub(other Money) (*Money, error) {
	if m.CurrencyCode != other.CurrencyCode {
		return nil, fmt.Errorf("Cannot subtract %v and %v", m.CurrencyCode, other.CurrencyCode)
	}

	return &Money{
		ValueMinorUnits: m.ValueMinorUnits - other.ValueMinorUnits,
		CurrencyCode:    m.CurrencyCode,
	}, nil
}
