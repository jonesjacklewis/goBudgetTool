package money

import (
	"fmt"
	"math"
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

// Parse parses a GBP amount such as "£1,234.56" or "-0.05" and returns it as Money.
//
// Rules:
//   - Leading and trailing spaces are ignored.
//   - The amount may start with an optional minus sign and an optional £,
//     in either order ("-£5" and "£-5" are both -£5.00). A minus sign or £
//     anywhere else is an error.
//   - There may be at most one decimal point, with at most two digits after
//     it. Either side may be empty (".5" is £0.50, "5." is £5.00), but there
//     must be at least one digit.
//   - Commas may appear before the decimal point in any grouping
//     ("1,000", "12,34,567"), but not at the start or end of that part,
//     next to each other, or after the decimal point.
//   - Leading zeros are allowed ("0500" is £500.00).
//   - The amount must fit in an int64 number of pence.
func Parse(amount string) (Money, error) {

	strippedAmount := strings.TrimSpace(amount)
	isNegative := false

	if strippedAmount == "" {
		return Money{}, fmt.Errorf("parse %q: empty amount", amount)
	}

	// -£, £, £-
	if strings.HasPrefix(strippedAmount, "-£") || strings.HasPrefix(strippedAmount, "£-") {
		strippedAmount = strings.TrimPrefix(strippedAmount, "-£")
		strippedAmount = strings.TrimPrefix(strippedAmount, "£-")
		isNegative = true
	} else if afterStrippingPound, ok := strings.CutPrefix(strippedAmount, "£"); ok {
		strippedAmount = afterStrippingPound
	} else if afterStrippingNegative, ok := strings.CutPrefix(strippedAmount, "-"); ok {
		strippedAmount = afterStrippingNegative
		isNegative = true
	}

	if strings.Contains(strippedAmount, "£") || strings.Contains(strippedAmount, "-") {
		return Money{}, fmt.Errorf("parse %q: misplaced £ or minus sign", amount)
	}

	var parts []string

	if strings.Count(strippedAmount, ".") > 1 {
		return Money{}, fmt.Errorf("parse %q: more than one decimal point", amount)
	}

	for part := range strings.SplitSeq(strippedAmount, ".") {
		if strings.TrimSpace(part) != "" {
			parts = append(parts, part)
		}
	}

	var majorPartString string
	var minorUnitPart string

	if len(parts) > 2 {
		return Money{}, fmt.Errorf("parse %q: more than one decimal point", amount)
	}

	if len(parts) == 2 {
		majorPartString = parts[0]
		minorUnitPart = parts[1]
	}

	if len(parts) == 1 {
		if strings.HasPrefix(strippedAmount, ".") {
			majorPartString = "0"
			minorUnitPart = strings.TrimPrefix(strippedAmount, ".")
		} else {
			majorPartString = parts[0]
			minorUnitPart = "00"
		}

	}

	majorPartSlice := strings.SplitSeq(majorPartString, ",")

	for part := range majorPartSlice {
		if !isDigits(part) {
			return Money{}, fmt.Errorf("parse %q: invalid characters or comma placement", amount)
		}
	}

	if !isDigits(minorUnitPart) {
		return Money{}, fmt.Errorf("parse %q: invalid characters or comma placement", amount)
	}

	majorPartString = strings.ReplaceAll(majorPartString, ",", "")

	majorPartInt, err := strconv.ParseInt(majorPartString, 10, 64)

	if err != nil {
		return Money{}, fmt.Errorf("parse %q: invalid pounds: %w", amount, err)
	}

	if len(minorUnitPart) > 2 {
		return Money{}, fmt.Errorf("parse %q: more than two digits after the decimal point", amount)
	}

	if len(minorUnitPart) == 1 {
		minorUnitPart = minorUnitPart + "0"
	}

	minorUnitInt, err := strconv.ParseInt(minorUnitPart, 10, 64)
	if err != nil {
		return Money{}, fmt.Errorf("parse %q: invalid pence: %w", amount, err)
	}

	if majorPartInt > (math.MaxInt64-minorUnitInt)/100 {
		return Money{}, fmt.Errorf("parse %q: would cause an overflow", amount)
	}

	valueMinorUnits := majorPartInt*100 + minorUnitInt

	if isNegative {
		valueMinorUnits = -valueMinorUnits
	}

	return New(valueMinorUnits, "GBP")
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
