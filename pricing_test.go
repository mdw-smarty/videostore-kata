package videostore

import "testing"

func TestRegularMoviePricingCharge(t *testing.T) {
	cases := []struct {
		name       string
		daysRented int
		wantCharge float64
	}{
		{"one day, within free period", 1, 2},
		{"two days, at free period boundary", 2, 2},
		{"three days, one day past boundary", 3, 3.5},
		{"five days, three days past boundary", 5, 6.5},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			pricing := priceFor(RegularMovie)
			if got := pricing.Charge(test.daysRented); got != test.wantCharge {
				t.Errorf("Charge(%d) = %v, want %v", test.daysRented, got, test.wantCharge)
			}
		})
	}
}

func TestChildrensMoviePricingCharge(t *testing.T) {
	cases := []struct {
		name       string
		daysRented int
		wantCharge float64
	}{
		{"one day, within free period", 1, 1.5},
		{"three days, at free period boundary", 3, 1.5},
		{"four days, one day past boundary", 4, 3},
		{"six days, three days past boundary", 6, 6},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			pricing := priceFor(ChildrensMovie)
			if got := pricing.Charge(test.daysRented); got != test.wantCharge {
				t.Errorf("Charge(%d) = %v, want %v", test.daysRented, got, test.wantCharge)
			}
		})
	}
}

func TestFlatRatePricingAlwaysEarnsOnePoint(t *testing.T) {
	cases := []struct {
		name string
		code PriceCode
	}{
		{"regular movie", RegularMovie},
		{"childrens movie", ChildrensMovie},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			pricing := priceFor(test.code)
			if got := pricing.Points(1); got != 1 {
				t.Errorf("Points(1) = %v, want 1", got)
			}
			if got := pricing.Points(10); got != 1 {
				t.Errorf("Points(10) = %v, want 1", got)
			}
		})
	}
}

func TestNewReleasePricingCharge(t *testing.T) {
	cases := []struct {
		name       string
		daysRented int
		wantCharge float64
	}{
		{"one day", 1, 3},
		{"three days", 3, 9},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			pricing := priceFor(NewRelease)
			if got := pricing.Charge(test.daysRented); got != test.wantCharge {
				t.Errorf("Charge(%d) = %v, want %v", test.daysRented, got, test.wantCharge)
			}
		})
	}
}

func TestNewReleasePricingPoints(t *testing.T) {
	cases := []struct {
		name       string
		daysRented int
		wantPoints int
	}{
		{"one day earns a single point", 1, 1},
		{"two days earns a bonus point", 2, 2},
		{"many days still earns just the bonus point", 5, 2},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			pricing := priceFor(NewRelease)
			if got := pricing.Points(test.daysRented); got != test.wantPoints {
				t.Errorf("Points(%d) = %v, want %v", test.daysRented, got, test.wantPoints)
			}
		})
	}
}
