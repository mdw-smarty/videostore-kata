package videostore

import "testing"

func TestRentalChargesAndPoints(t *testing.T) {
	cases := []struct {
		name   string
		code   PriceCode
		days   int
		charge float64
		points int
	}{
		{name: "regular, within grace period", code: RegularMovie, days: 1, charge: 2.0, points: 1},
		{name: "regular, at grace boundary", code: RegularMovie, days: 2, charge: 2.0, points: 1},
		{name: "regular, beyond grace period", code: RegularMovie, days: 3, charge: 3.5, points: 1},
		{name: "childrens, within grace period", code: ChildrensMovie, days: 3, charge: 1.5, points: 1},
		{name: "childrens, beyond grace period", code: ChildrensMovie, days: 4, charge: 3.0, points: 1},
		{name: "new release, single day", code: NewRelease, days: 1, charge: 3.0, points: 1},
		{name: "new release, multiple days", code: NewRelease, days: 3, charge: 9.0, points: 2},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			rental := &Rental{Movie: &Movie{Title: "Any", PriceCode: test.code}, DaysRented: test.days}
			if charge := rental.Charge(); charge != test.charge {
				t.Errorf("charge: got %v, want %v", charge, test.charge)
			}
			if points := rental.Points(); points != test.points {
				t.Errorf("points: got %v, want %v", points, test.points)
			}
		})
	}
}

func TestCustomerStatement(t *testing.T) {
	customer := &Customer{name: "Fred"}
	customer.Add(&Rental{Movie: &Movie{Title: "The Cell", PriceCode: NewRelease}, DaysRented: 3})
	customer.Add(&Rental{Movie: &Movie{Title: "The Tigger Movie", PriceCode: ChildrensMovie}, DaysRented: 4})

	want := "" +
		"Rental Record for Fred\n" +
		"\tThe Cell\t9\n" +
		"\tThe Tigger Movie\t3\n" +
		"You owed 12\n" +
		"You earned 3 frequent renter points\n"

	if got := customer.Statement(); got != want {
		t.Errorf("\n got: %q\nwant: %q", got, want)
	}
}
