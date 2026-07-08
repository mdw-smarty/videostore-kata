package videostore

import "testing"

// TestRentalChargesAndPoints verifies the business rules directly, one row per
// (price code, days-rented) scenario. Each price code is exercised at its
// free-days boundary and beyond it, so the pricing math is pinned down without
// depending on how a statement happens to be formatted.
func TestRentalChargesAndPoints(t *testing.T) {
	cases := []struct {
		name       string
		priceCode  PriceCode
		days       int
		wantCharge float64
		wantPoints int
	}{
		{name: "regular at free-days boundary", priceCode: RegularMovie, days: 2, wantCharge: 2, wantPoints: 1},
		{name: "regular beyond boundary", priceCode: RegularMovie, days: 4, wantCharge: 5, wantPoints: 1},
		{name: "childrens at free-days boundary", priceCode: ChildrensMovie, days: 3, wantCharge: 1.5, wantPoints: 1},
		{name: "childrens beyond boundary", priceCode: ChildrensMovie, days: 5, wantCharge: 4.5, wantPoints: 1},
		{name: "new release single day earns no bonus", priceCode: NewRelease, days: 1, wantCharge: 3, wantPoints: 1},
		{name: "new release multiple days earns bonus", priceCode: NewRelease, days: 3, wantCharge: 9, wantPoints: 2},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rental := &Rental{Movie: &Movie{Title: c.name, PriceCode: c.priceCode}, DaysRented: c.days}
			if got := rental.Charge(); got != c.wantCharge {
				t.Errorf("Charge() = %v, want %v", got, c.wantCharge)
			}
			if got := rental.Points(); got != c.wantPoints {
				t.Errorf("Points() = %d, want %d", got, c.wantPoints)
			}
		})
	}
}

// TestCustomerTotals verifies aggregation across rentals as a business rule,
// independent of the statement text.
func TestCustomerTotals(t *testing.T) {
	customer := &Customer{name: "Fred"}
	customer.Add(&Rental{Movie: &Movie{Title: "The Cell", PriceCode: NewRelease}, DaysRented: 3})
	customer.Add(&Rental{Movie: &Movie{Title: "8 1/2", PriceCode: RegularMovie}, DaysRented: 2})

	if got, want := customer.TotalCharge(), 11.0; got != want {
		t.Errorf("TotalCharge() = %v, want %v", got, want)
	}
	if got, want := customer.TotalPoints(), 3; got != want {
		t.Errorf("TotalPoints() = %d, want %d", got, want)
	}
}

// TestStatement verifies only the presentation: the header, per-line layout,
// and footer. The numeric values it shows are already proven by the rule tests
// above, so this test is about the template, not the business logic.
func TestStatement(t *testing.T) {
	customer := &Customer{name: "Fred"}
	customer.Add(&Rental{Movie: &Movie{Title: "The Cell", PriceCode: NewRelease}, DaysRented: 3})
	customer.Add(&Rental{Movie: &Movie{Title: "The Tigger Movie", PriceCode: ChildrensMovie}, DaysRented: 3})

	want := "Rental Record for Fred\n" +
		"\tThe Cell\t9\n" +
		"\tThe Tigger Movie\t1.5\n" +
		"You owed 10.5\n" +
		"You earned 3 frequent renter points\n"
	if got := customer.Statement(); got != want {
		t.Errorf("\ngot:  %q\nwant: %q", got, want)
	}
}
