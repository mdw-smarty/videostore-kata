package videostore

import "testing"

func TestRentalAmountAndPoints(t *testing.T) {
	cases := []struct {
		name       string
		priceCode  PriceCode
		daysRented int
		wantAmount float64
		wantPoints int
	}{
		{name: "regular single day", priceCode: RegularMovie, daysRented: 1, wantAmount: 2, wantPoints: 1},
		{name: "regular at boundary", priceCode: RegularMovie, daysRented: 2, wantAmount: 2, wantPoints: 1},
		{name: "regular one past boundary", priceCode: RegularMovie, daysRented: 3, wantAmount: 3.5, wantPoints: 1},
		{name: "regular two past boundary", priceCode: RegularMovie, daysRented: 4, wantAmount: 5, wantPoints: 1},
		{name: "childrens single day", priceCode: ChildrensMovie, daysRented: 1, wantAmount: 1.5, wantPoints: 1},
		{name: "childrens at boundary", priceCode: ChildrensMovie, daysRented: 3, wantAmount: 1.5, wantPoints: 1},
		{name: "childrens one past boundary", priceCode: ChildrensMovie, daysRented: 4, wantAmount: 3, wantPoints: 1},
		{name: "childrens two past boundary", priceCode: ChildrensMovie, daysRented: 5, wantAmount: 4.5, wantPoints: 1},
		{name: "new release single day", priceCode: NewRelease, daysRented: 1, wantAmount: 3, wantPoints: 1},
		{name: "new release two days", priceCode: NewRelease, daysRented: 2, wantAmount: 6, wantPoints: 2},
		{name: "new release three days", priceCode: NewRelease, daysRented: 3, wantAmount: 9, wantPoints: 2},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			rental := &Rental{
				Movie:      &Movie{Title: "irrelevant", PriceCode: test.priceCode},
				DaysRented: test.daysRented,
			}
			if got := rental.Amount(); got != test.wantAmount {
				t.Errorf("Amount() == %v, want %v", got, test.wantAmount)
			}
			if got := rental.Points(); got != test.wantPoints {
				t.Errorf("Points() == %d, want %d", got, test.wantPoints)
			}
		})
	}
}

func TestRentalAmountUnknownPriceCode(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("expected panic for unknown price code")
		}
	}()
	rental := &Rental{
		Movie:      &Movie{Title: "irrelevant", PriceCode: PriceCode(42)},
		DaysRented: 1,
	}
	_ = rental.Amount()
}

func TestStatement(t *testing.T) {
	customer := &Customer{name: "Fred"}
	customer.Add(&Rental{Movie: &Movie{Title: "Plan 9 from Outer Space", PriceCode: RegularMovie}, DaysRented: 3})
	customer.Add(&Rental{Movie: &Movie{Title: "The Tigger Movie", PriceCode: ChildrensMovie}, DaysRented: 4})
	customer.Add(&Rental{Movie: &Movie{Title: "The Cell", PriceCode: NewRelease}, DaysRented: 3})

	want := "Rental Record for Fred\n" +
		"\tPlan 9 from Outer Space\t3.5\n" +
		"\tThe Tigger Movie\t3\n" +
		"\tThe Cell\t9\n" +
		"You owed 15.5\n" +
		"You earned 4 frequent renter points\n"
	if got := customer.Statement(); got != want {
		t.Errorf("Got: %s\nWant: %s", got, want)
	}
}

func TestStatementWithNoRentals(t *testing.T) {
	customer := &Customer{name: "Fred"}

	want := "Rental Record for Fred\n" +
		"You owed 0\n" +
		"You earned 0 frequent renter points\n"
	if got := customer.Statement(); got != want {
		t.Errorf("Got: %s\nWant: %s", got, want)
	}
}
