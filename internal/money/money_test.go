package money

import "testing"

// gbp builds a GBP amount from a number of pence, to keep the tables short.
func gbp(pence int64) Money {
	return Money{ValueMinorUnits: pence, CurrencyCode: "GBP"}
}

func TestParse(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    Money
		wantErr bool
	}{
		{name: "pounds and pence", input: "12.34", want: gbp(1234)},
		{name: "pounds and pence, odd pence", input: "12.35", want: gbp(1235)},
		{name: "negative pence only", input: "-0.05", want: gbp(-5)},
		{name: "no pence", input: "12", want: gbp(1200)},
		{name: "one digit of pence", input: "12.3", want: gbp(1230)},
		{name: "comma separator", input: "1,000", want: gbp(100000)},
		{name: "pound sign", input: "£1", want: gbp(100)},
		{name: "pound sign and comma", input: "£1,234.56", want: gbp(123456)},

		{name: "empty string", input: "", wantErr: true},
		{name: "letters", input: "abc", wantErr: true},
		{name: "three digits of pence", input: "1.234", wantErr: true},
		{name: "two decimal points", input: "1.2.3", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.input)

			if tt.wantErr {
				if err == nil {
					t.Fatalf("Parse(%q) error = nil, want an error", tt.input)
				}
				if got != nil {
					t.Fatalf("Parse(%q) = %v, want nil", tt.input, *got)
				}
				return
			}

			if err != nil {
				t.Fatalf("Parse(%q) unexpected error: %v", tt.input, err)
			}
			if got == nil {
				t.Fatalf("Parse(%q) = nil, want %v", tt.input, tt.want)
			}
			if *got != tt.want {
				t.Errorf("Parse(%q) = %+v, want %+v", tt.input, *got, tt.want)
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
		{name: "pounds and pence", money: gbp(1234), want: "£12.34"},
		{name: "pounds and pence, odd pence", money: gbp(1235), want: "£12.35"},
		{name: "negative pence only", money: gbp(-5), want: "-£0.05"},
		{name: "thousands separator", money: gbp(123456), want: "£1,234.56"},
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
		{name: "same currency", a: gbp(100), b: gbp(200), want: gbp(300)},
		{
			name:    "mismatched currency",
			a:       gbp(100),
			b:       Money{ValueMinorUnits: 200, CurrencyCode: "USD"},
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
				if got != nil {
					t.Fatalf("%+v.Add(%+v) = %+v, want nil", tt.a, tt.b, *got)
				}
				return
			}

			if err != nil {
				t.Fatalf("%+v.Add(%+v) unexpected error: %v", tt.a, tt.b, err)
			}
			if got == nil {
				t.Fatalf("%+v.Add(%+v) = nil, want %+v", tt.a, tt.b, tt.want)
			}
			if *got != tt.want {
				t.Errorf("%+v.Add(%+v) = %+v, want %+v", tt.a, tt.b, *got, tt.want)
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
		{name: "result goes negative", a: gbp(100), b: gbp(200), want: gbp(-100)},
		{
			name:    "mismatched currency",
			a:       gbp(100),
			b:       Money{ValueMinorUnits: 200, CurrencyCode: "USD"},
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
				if got != nil {
					t.Fatalf("%+v.Sub(%+v) = %+v, want nil", tt.a, tt.b, *got)
				}
				return
			}

			if err != nil {
				t.Fatalf("%+v.Sub(%+v) unexpected error: %v", tt.a, tt.b, err)
			}
			if got == nil {
				t.Fatalf("%+v.Sub(%+v) = nil, want %+v", tt.a, tt.b, tt.want)
			}
			if *got != tt.want {
				t.Errorf("%+v.Sub(%+v) = %+v, want %+v", tt.a, tt.b, *got, tt.want)
			}
		})
	}
}
