package money

import (
	"fmt"
	"math"
	"sync"
	"testing"
)

// mustGBP builds a GBP amount from a number of pence, and panics if the creation fails.
func mustGBP(pence int64) Money {
	value, err := New(pence, "GBP")
	if err != nil {
		panic(err)
	}
	return value
}

// mustUSD builds a USD amount from a number of cents, and panics if the creation fails.
func mustUSD(cents int64) Money {
	value, err := New(cents, "USD")
	if err != nil {
		panic(err)
	}
	return value
}

func TestNew(t *testing.T) {
	tests := []struct {
		name           string
		inputMinorUnit int64
		inputCurrency  string
		want           Money
		wantErr        bool
	}{
		{name: "valid GBP", inputMinorUnit: 100, inputCurrency: "GBP", want: Money{valueMinorUnits: 100, currencyCode: "GBP"}},
		{name: "valid USD", inputMinorUnit: 100, inputCurrency: "USD", want: Money{valueMinorUnits: 100, currencyCode: "USD"}},
		{name: "invalid currency", inputMinorUnit: 100, inputCurrency: "EUR", wantErr: true},
		{name: "lowercase currency", inputMinorUnit: 100, inputCurrency: "gbp", want: Money{valueMinorUnits: 100, currencyCode: "GBP"}},
		{name: "empty currency", inputMinorUnit: 100, inputCurrency: "", wantErr: true},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {
			got, err := New(tt.inputMinorUnit, tt.inputCurrency)

			if tt.wantErr {
				if err == nil {
					t.Fatalf("New(%d, %q) error = nil, want an error", tt.inputMinorUnit, tt.inputCurrency)
				}
				return
			}

			if got != tt.want {
				t.Errorf("New(%d, %q) = %+v, want %+v", tt.inputMinorUnit, tt.inputCurrency, got, tt.want)
			}

		})

	}

}

func TestParse(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    Money
		wantErr bool
	}{
		{name: "pounds and pence", input: "12.34", want: mustGBP(1234)},
		{name: "pounds and pence, odd pence", input: "12.35", want: mustGBP(1235)},
		{name: "negative pence only", input: "-0.05", want: mustGBP(-5)},
		{name: "no pence", input: "12", want: mustGBP(1200)},
		{name: "one digit of pence", input: "12.3", want: mustGBP(1230)},
		{name: "comma separator", input: "1,000", want: mustGBP(100000)},
		{name: "pound sign", input: "£1", want: mustGBP(100)},
		{name: "negative pound sign", input: "-£1", want: mustGBP(-100)},
		{name: "pound sign negative", input: "£-1", want: mustGBP(-100)},
		{name: "pound sign and comma", input: "£1,234.56", want: mustGBP(123456)},
		{name: "just pounds", input: "5.", want: mustGBP(500)},
		{name: "with spacing", input: "    5.", want: mustGBP(500)},
		{name: "too many £ signs", input: "££1,234.56", wantErr: true},
		{name: "minus sign on both sides of £", input: "-£-1,234.56", wantErr: true},
		{name: "two leading minus signs", input: "--1,234.56", wantErr: true},
		{name: "empty string", input: "", wantErr: true},
		{name: "letters", input: "abc", wantErr: true},
		{name: "three digits of pence", input: "1.234", wantErr: true},
		{name: "two decimal points", input: "1.2.3", wantErr: true},
		{name: "overflow test", input: "92233720368547758.08", wantErr: true},
		{name: "odd commas fail", input: ",,5", wantErr: true},
		{name: "odd commas fail 2", input: "1,,000", wantErr: true},
		{name: "odd commas fail 3", input: "500,", wantErr: true},
		{name: "comma after decimal should fail", input: "1.0,5", wantErr: true},
		{name: "too many decimal", input: "1..2", wantErr: true},
		{name: "too many decimal 2", input: "5..", wantErr: true},
		{name: "largest amount", input: "92233720368547758.07", want: mustGBP(9223372036854775807)},
		{name: "one penny over largest", input: "92233720368547758.08", wantErr: true},
		{name: "overflow wraps to small positive", input: "922337203685477581", wantErr: true},
		{name: "overflow wraps to small positive 2", input: "184467440737095517.00", wantErr: true},
		{name: "most negative amount", input: "-92233720368547758.07", want: mustGBP(-9223372036854775807)},
		{name: "one penny below most negative", input: "-92233720368547758.08", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.input)

			if tt.wantErr {
				if err == nil {
					t.Fatalf("Parse(%q) error = nil, want an error", tt.input)
				}

				return
			}

			if err != nil {
				t.Fatalf("Parse(%q) unexpected error: %v", tt.input, err)
			}

			if got != tt.want {
				t.Errorf("Parse(%q) = %+v, want %+v", tt.input, got, tt.want)
			}
		})
	}
}

func TestString(t *testing.T) {
	tests := []struct {
		name  string
		money Money
		want  string
	}{
		{name: "pounds and pence", money: mustGBP(1234), want: "£12.34"},
		{name: "pounds and pence, odd pence", money: mustGBP(1235), want: "£12.35"},
		{name: "negative pence only", money: mustGBP(-5), want: "-£0.05"},
		{name: "thousands separator", money: mustGBP(123456), want: "£1,234.56"},
		{name: "positive dollars", money: mustUSD(100011), want: "$1,000.11"},
		{name: "negative dollars", money: mustUSD(-100011), want: "-$1,000.11"},
		{name: "default currency", money: Money{valueMinorUnits: 1234, currencyCode: "EUR"}, want: "¤12.34"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.money.String(); got != tt.want {
				t.Errorf("%+v.String() = %q, want %q", tt.money, got, tt.want)
			}
		})
	}
}

func TestAdd(t *testing.T) {
	tests := []struct {
		name    string
		a, b    Money
		want    Money
		wantErr bool
	}{
		{name: "same currency", a: mustGBP(100), b: mustGBP(200), want: mustGBP(300)},
		{
			name:    "mismatched currency",
			a:       mustGBP(100),
			b:       mustUSD(200),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.a.Add(tt.b)

			if tt.wantErr {
				if err == nil {
					t.Fatalf("%+v.Add(%+v) error = nil, want an error", tt.a, tt.b)
				}

				return
			}

			if err != nil {
				t.Fatalf("%+v.Add(%+v) unexpected error: %v", tt.a, tt.b, err)
			}

			if got != tt.want {
				t.Errorf("%+v.Add(%+v) = %+v, want %+v", tt.a, tt.b, got, tt.want)
			}
		})
	}
}

func TestSub(t *testing.T) {
	tests := []struct {
		name    string
		a, b    Money
		want    Money
		wantErr bool
	}{
		{name: "result goes negative", a: mustGBP(100), b: mustGBP(200), want: mustGBP(-100)},
		{
			name:    "mismatched currency",
			a:       mustGBP(100),
			b:       mustUSD(200),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.a.Sub(tt.b)

			if tt.wantErr {
				if err == nil {
					t.Fatalf("%+v.Sub(%+v) error = nil, want an error", tt.a, tt.b)
				}

				return
			}

			if err != nil {
				t.Fatalf("%+v.Sub(%+v) unexpected error: %v", tt.a, tt.b, err)
			}

			if got != tt.want {
				t.Errorf("%+v.Sub(%+v) = %+v, want %+v", tt.a, tt.b, got, tt.want)
			}
		})
	}
}

// TestStringConcurrent tests the concurrency safety of the String method of Money.
// Mainly useful when run with the race detector enabled.
func TestStringConcurrent(t *testing.T) {
	const goroutines = 100
	wg := sync.WaitGroup{}

	wg.Add(goroutines)

	for i := range goroutines {
		go func() {
			defer wg.Done()
			m := mustGBP(int64(i))
			expected := fmt.Sprintf("£0.%02d", i)
			got := m.String()
			if got != expected {
				t.Errorf("got %q, want %q", got, expected)
			}
		}()
	}
	wg.Wait()
}

// FuzzStringParse checks that formatting any amount with String and parsing
// the result with Parse gives back the same Money.
//
// math.MinInt64 is skipped: Parse only accepts the symmetric range
// -MaxInt64..MaxInt64, and String cannot negate MinInt64.
func FuzzStringParse(f *testing.F) {
	seeds := []int64{
		0, 5, -5, 99, 100, 1230, 1234, -1234,
		100000, 123456, 100000000,
		math.MaxInt64, -math.MaxInt64,
	}
	for _, s := range seeds {
		f.Add(s)
	}

	f.Fuzz(func(t *testing.T, pence int64) {
		if pence == math.MinInt64 {
			t.Skip("outside the range Parse accepts")
		}

		want := mustGBP(pence)
		formatted := want.String()

		got, err := Parse(formatted)
		if err != nil {
			t.Fatalf("Parse(%q) unexpected error: %v (from %d pence)", formatted, err, pence)
		}
		if got != want {
			t.Fatalf("Parse(%q) = %+v, want %+v", formatted, got, want)
		}
	})
}

// FuzzParse checks that parsing any valid string and then formatting it with String
// gives back a string that can be parsed to the same Money value.
func FuzzParse(f *testing.F) {

	valid := []string{
		"12.34", "-£5", "£-5", ".5", "5.", "12,34,567", "0500", " 5 ", "92233720368547758.07",
	}
	invalid := []string{
		"1..2", ",500", "1.0,5", "5£", "92233720368547758.08", "",
	}

	for _, s := range valid {
		f.Add(s)
	}

	for _, s := range invalid {
		f.Add(s)
	}

	f.Fuzz(func(t *testing.T, amount string) {
		value, err := Parse(amount)

		if err != nil {
			return
		}

		formatted := value.String()
		got, err := Parse(formatted)
		if err != nil {
			t.Fatalf("Parse(%q) unexpected error: %v", formatted, err)
		}
		if got != value {
			t.Fatalf("Parse(%q) = %+v, want %+v", formatted, got, value)
		}
	})
}
