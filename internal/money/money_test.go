package money

import (
	"testing"
)

func TestParse_12Point34IsReturnedAs1234GBP(t *testing.T) {
	input := "12.34"
	expect := Money{
		ValueMinorUnits: 1234,
		CurrencyCode:    "GBP",
	}
	gotPointer, err := Parse(input)

	if err != nil {
		t.Fatal("Expected err to be nil")
	}

	if gotPointer == nil {
		t.Fatal("Expected gotPointer not to be nil")
	}

	got := *gotPointer

	if got.ValueMinorUnits != expect.ValueMinorUnits {
		t.Fatalf("Expected %v, got %v", expect.ValueMinorUnits, expect.CurrencyCode)
	}

	if got.CurrencyCode != expect.CurrencyCode {
		t.Fatalf("Expected %v, got %v", expect.CurrencyCode, expect.CurrencyCode)
	}
}

func TestParse_12Point35IsReturnedAs1235GBP(t *testing.T) {
	input := "12.35"
	expect := Money{
		ValueMinorUnits: 1235,
		CurrencyCode:    "GBP",
	}
	gotPointer, err := Parse(input)

	if err != nil {
		t.Fatal("Expected err to be nil")
	}

	if gotPointer == nil {
		t.Fatal("Expected gotPointer not to be nil")
	}

	got := *gotPointer

	if got.ValueMinorUnits != expect.ValueMinorUnits {
		t.Fatalf("Expected %v, got %v", expect.ValueMinorUnits, expect.CurrencyCode)
	}

	if got.CurrencyCode != expect.CurrencyCode {
		t.Fatalf("Expected %v, got %v", expect.CurrencyCode, expect.CurrencyCode)
	}
}

func TestParse_NegativeZeroPointZeroPoint_ReturnedCorrectly(t *testing.T) {
	input := "-0.05"
	expect := Money{
		ValueMinorUnits: -5,
		CurrencyCode:    "GBP",
	}
	gotPointer, err := Parse(input)

	if err != nil {
		t.Fatalf("Expected err to be nil: %v", err)
	}

	if gotPointer == nil {
		t.Fatal("Expected gotPointer not to be nil")
	}

	got := *gotPointer

	if got.ValueMinorUnits != expect.ValueMinorUnits {
		t.Fatalf("Expected %v, got %v", expect.ValueMinorUnits, expect.CurrencyCode)
	}

	if got.CurrencyCode != expect.CurrencyCode {
		t.Fatalf("Expected %v, got %v", expect.CurrencyCode, expect.CurrencyCode)
	}
}

func TestParse_NoPenceComponent_ReturnedCorrectly(t *testing.T) {
	input := "12"
	expect := Money{
		ValueMinorUnits: 1200,
		CurrencyCode:    "GBP",
	}
	gotPointer, err := Parse(input)

	if err != nil {
		t.Fatal("Expected err to be nil")
	}

	if gotPointer == nil {
		t.Fatal("Expected gotPointer not to be nil")
	}

	got := *gotPointer

	if got.ValueMinorUnits != expect.ValueMinorUnits {
		t.Fatalf("Expected %v, got %v", expect.ValueMinorUnits, expect.CurrencyCode)
	}

	if got.CurrencyCode != expect.CurrencyCode {
		t.Fatalf("Expected %v, got %v", expect.CurrencyCode, expect.CurrencyCode)
	}
}

func TestParse_NoUnitPenceComponent_ReturnedCorrectly(t *testing.T) {
	input := "12.3"
	expect := Money{
		ValueMinorUnits: 1230,
		CurrencyCode:    "GBP",
	}
	gotPointer, err := Parse(input)

	if err != nil {
		t.Fatal("Expected err to be nil")
	}

	if gotPointer == nil {
		t.Fatal("Expected gotPointer not to be nil")
	}

	got := *gotPointer

	if got.ValueMinorUnits != expect.ValueMinorUnits {
		t.Fatalf("Expected %v, got %v", expect.ValueMinorUnits, got.ValueMinorUnits)
	}

	if got.CurrencyCode != expect.CurrencyCode {
		t.Fatalf("Expected %v, got %v", expect.CurrencyCode, got.CurrencyCode)
	}
}

func TestParse_CommasParsed_ReturnedCorrectly(t *testing.T) {
	input := "1,000"
	expect := Money{
		ValueMinorUnits: 100000,
		CurrencyCode:    "GBP",
	}
	gotPointer, err := Parse(input)

	if err != nil {
		t.Fatalf("Expected err to be nil: %v", err)
	}

	if gotPointer == nil {
		t.Fatal("Expected gotPointer not to be nil")
	}

	got := *gotPointer

	if got.ValueMinorUnits != expect.ValueMinorUnits {
		t.Fatalf("Expected %v, got %v", expect.ValueMinorUnits, expect.CurrencyCode)
	}

	if got.CurrencyCode != expect.CurrencyCode {
		t.Fatalf("Expected %v, got %v", expect.CurrencyCode, expect.CurrencyCode)
	}
}

func TestParse_PoundSignParsed_ReturnedCorrectly(t *testing.T) {
	input := "£1"
	expect := Money{
		ValueMinorUnits: 100,
		CurrencyCode:    "GBP",
	}
	gotPointer, err := Parse(input)

	if err != nil {
		t.Fatalf("Expected err to be nil %v", err)
	}

	if gotPointer == nil {
		t.Fatal("Expected gotPointer not to be nil")
	}

	got := *gotPointer

	if got.ValueMinorUnits != expect.ValueMinorUnits {
		t.Fatalf("Expected %v, got %v", expect.ValueMinorUnits, expect.CurrencyCode)
	}

	if got.CurrencyCode != expect.CurrencyCode {
		t.Fatalf("Expected %v, got %v", expect.CurrencyCode, expect.CurrencyCode)
	}
}

func TestParse_PoundSignAndCommasParsed_ReturnedCorrectly(t *testing.T) {
	input := "£1,000"
	expect := Money{
		ValueMinorUnits: 100000,
		CurrencyCode:    "GBP",
	}
	gotPointer, err := Parse(input)

	if err != nil {
		t.Fatalf("Expected err to be nil %v", err)
	}

	if gotPointer == nil {
		t.Fatal("Expected gotPointer not to be nil")
	}

	got := *gotPointer

	if got.ValueMinorUnits != expect.ValueMinorUnits {
		t.Fatalf("Expected %v, got %v", expect.ValueMinorUnits, expect.CurrencyCode)
	}

	if got.CurrencyCode != expect.CurrencyCode {
		t.Fatalf("Expected %v, got %v", expect.CurrencyCode, expect.CurrencyCode)
	}
}

func TestParse_EmptyString_ReturnsError(t *testing.T) {
	input := ""

	gotPointer, err := Parse(input)

	if err == nil {
		t.Fatal("Expected err not to be nil")
	}

	if gotPointer != nil {
		t.Fatal("Expected to get nil, but got some value")
	}

}

func TestParse_Letters_ReturnsError(t *testing.T) {
	input := "abc"

	gotPointer, err := Parse(input)

	if err == nil {
		t.Fatal("Expected err not to be nil")
	}

	if gotPointer != nil {
		t.Fatal("Expected to get nil, but got some value")
	}

}

func TestParse_TooManyNumbersAfterDecimaml_ReturnsError(t *testing.T) {
	input := "1.234"

	gotPointer, err := Parse(input)

	if err == nil {
		t.Fatal("Expected err not to be nil")
	}

	if gotPointer != nil {
		t.Fatal("Expected to get nil, but got some value")
	}

}

func TestParse_TooManyDecimals_ReturnsError(t *testing.T) {
	input := "1.2.3"

	gotPointer, err := Parse(input)

	if err == nil {
		t.Fatal("Expected err not to be nil")
	}

	if gotPointer != nil {
		t.Fatal("Expected to get nil, but got some value")
	}

}

func TestString_1234_ReturnsCorrectly(t *testing.T) {
	m := Money{
		ValueMinorUnits: 1234,
		CurrencyCode:    "GBP",
	}

	expected := "£12.34"
	result := m.String()

	if expected != result {
		t.Fatalf("Expected %v, Got %v", expected, result)
	}
}

func TestString_1235_ReturnsCorrectly(t *testing.T) {
	m := Money{
		ValueMinorUnits: 1235,
		CurrencyCode:    "GBP",
	}

	expected := "£12.35"
	result := m.String()

	if expected != result {
		t.Fatalf("Expected %v, Got %v", expected, result)
	}
}

func TestString_Negative_ReturnsCorrectly(t *testing.T) {
	m := Money{
		ValueMinorUnits: -5,
		CurrencyCode:    "GBP",
	}

	expected := "-£0.05"
	result := m.String()

	if expected != result {
		t.Fatalf("Expected %v, Got %v", expected, result)
	}
}

func TestString_Commas_ReturnsCorrectly(t *testing.T) {
	m := Money{
		ValueMinorUnits: 123456,
		CurrencyCode:    "GBP",
	}

	expected := "£1,234.56"
	result := m.String()

	if expected != result {
		t.Fatalf("Expected %v, Got %v", expected, result)
	}
}

func TestAdd_MismatchedCurrency_ShouldError(t *testing.T) {
	m1 := Money{
		ValueMinorUnits: 100,
		CurrencyCode:    "GBP",
	}

	m2 := Money{
		ValueMinorUnits: 200,
		CurrencyCode:    "USD",
	}

	result, err := m1.Add(m2)

	if err == nil {
		t.Fatal("Expected to get an error")
	}

	if result != nil {
		t.Fatal("Expected to get nil result")
	}

}

func TestAdd_ValidCriteria_ReturnCorrectly(t *testing.T) {
	m1 := Money{
		ValueMinorUnits: 100,
		CurrencyCode:    "GBP",
	}

	m2 := Money{
		ValueMinorUnits: 200,
		CurrencyCode:    "GBP",
	}

	expected := Money{
		ValueMinorUnits: 300,
		CurrencyCode:    "GBP",
	}

	result, err := m1.Add(m2)

	if err != nil {
		t.Fatalf("Expected no error but got %v", err)
	}

	if result == nil {
		t.Fatal("Did not expect nil result")
	}

	got := *result

	if got.CurrencyCode != expected.CurrencyCode {
		t.Fatalf("Expected %v, got %v", expected.CurrencyCode, got.CurrencyCode)
	}

	if got.ValueMinorUnits != expected.ValueMinorUnits {
		t.Fatalf("Expected %v, got %v", expected.ValueMinorUnits, got.ValueMinorUnits)
	}

}

func TestSub_MismatchedCurrency_ShouldError(t *testing.T) {
	m1 := Money{
		ValueMinorUnits: 100,
		CurrencyCode:    "GBP",
	}

	m2 := Money{
		ValueMinorUnits: 200,
		CurrencyCode:    "USD",
	}

	result, err := m1.Sub(m2)

	if err == nil {
		t.Fatal("Expected to get an error")
	}

	if result != nil {
		t.Fatal("Expected to get nil result")
	}

}

func TestSub_ValidCriteria_ReturnCorrectly(t *testing.T) {
	m1 := Money{
		ValueMinorUnits: 100,
		CurrencyCode:    "GBP",
	}

	m2 := Money{
		ValueMinorUnits: 200,
		CurrencyCode:    "GBP",
	}

	expected := Money{
		ValueMinorUnits: -100,
		CurrencyCode:    "GBP",
	}

	result, err := m1.Sub(m2)

	if err != nil {
		t.Fatalf("Expected no error but got %v", err)
	}

	if result == nil {
		t.Fatal("Did not expect nil result")
	}

	got := *result

	if got.CurrencyCode != expected.CurrencyCode {
		t.Fatalf("Expected %v, got %v", expected.CurrencyCode, got.CurrencyCode)
	}

	if got.ValueMinorUnits != expected.ValueMinorUnits {
		t.Fatalf("Expected %v, got %v", expected.ValueMinorUnits, got.ValueMinorUnits)
	}

}
