package money

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

// Money represents a monetary value with a currency code.
type Money struct {
	valueMinorUnits int64
	currencyCode    string
}

var (
	acceptedCurrencies = []string{"GBP", "USD"}
	printer            = message.NewPrinter(language.English) // safe for concurrent use as Sprint sets a new printer for each call
)

// New creates a new Money instance with the given value in minor units and currency code.
// It returns an error if the currency is not supported.
func New(minorUnits int64, currency string) (Money, error) {
	upperedCurrency := strings.ToUpper(currency)

	if !slices.Contains(acceptedCurrencies, upperedCurrency) {
		return Money{}, fmt.Errorf("%q is not a supported currency", currency)
	}

	return Money{
		valueMinorUnits: minorUnits,
		currencyCode:    upperedCurrency,
	}, nil
}

// ValueMinorUnits returns the value of the Money instance in minor units (e.g., pence for GBP, cents for USD).
func (m Money) ValueMinorUnits() int64 {
	return m.valueMinorUnits
}

// CurrencyCode returns the currency code of the Money instance.
func (m Money) CurrencyCode() string {
	return m.currencyCode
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

	majorPart := parts[0]

	if !isDigits(majorPart) {
		return Money{}, fmt.Errorf("%s can only include digits, £, ., and -", amount)
	}

	minorUnitPart := "00"

	if len(parts) == 2 {
		minorUnitPart = parts[1]
	}

	if !isDigits(minorUnitPart) {
		return Money{}, fmt.Errorf("%s can only include digits, £, ., and -", amount)
	}

	if len(minorUnitPart) > 2 {
		return Money{}, fmt.Errorf("%s contains too many digits after the decimal", amount)
	}

	if len(minorUnitPart) == 1 {
		minorUnitPart += "0"
	}

	majorInt, err := strconv.ParseInt(majorPart, 10, 64)

	if err != nil {
		return Money{}, fmt.Errorf("%s contains invalid digits", amount)
	}

	minorUnitInt, err := strconv.ParseInt(minorUnitPart, 10, 64)

	if err != nil {
		return Money{}, fmt.Errorf("%s contains invalid digits", amount)
	}

	minorValue := (majorInt * 100) + minorUnitInt

	if isNegative {
		minorValue *= -1
	}

	return New(minorValue, "GBP")
}

// String returns the string representation of the Money instance in the format "<currency symbol><major>.<minor>". For example, "£12.34".
func (m Money) String() string {
	isNegative := m.valueMinorUnits < 0
	absValue := m.valueMinorUnits

	if isNegative {
		absValue = -absValue
	}

	minorUnit := absValue % 100

	absValue /= 100

	minorUnitString := fmt.Sprintf("%02d", minorUnit)
	majorString := printer.Sprint(absValue)

	var sb strings.Builder

	if isNegative {
		sb.WriteString("-")
	}

	switch m.currencyCode {
	case "USD":
		sb.WriteString("$")
	case "GBP":
		sb.WriteString("£")
	default:
		sb.WriteString("¤")
	}

	sb.WriteString(majorString)
	sb.WriteString(".")
	sb.WriteString(minorUnitString)

	return sb.String()
}

// Add adds two Money instances with the same currency code and returns the result.
func (m Money) Add(other Money) (Money, error) {
	if m.currencyCode != other.currencyCode {
		return Money{}, fmt.Errorf("cannot add %v and %v", m.currencyCode, other.currencyCode)
	}

	return New(m.valueMinorUnits+other.valueMinorUnits, m.currencyCode)
}

// Sub subtracts another Money instance from the current one, ensuring the same currency code.
func (m Money) Sub(other Money) (Money, error) {
	if m.currencyCode != other.currencyCode {
		return Money{}, fmt.Errorf("cannot subtract %v and %v", m.currencyCode, other.currencyCode)
	}

	return New(m.valueMinorUnits-other.valueMinorUnits, m.currencyCode)
}
