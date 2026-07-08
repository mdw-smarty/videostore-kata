package videostore

import "testing"

func TestRentalBusinessRules(t *testing.T) {
	cases := []struct {
		name      string
		priceCode PriceCode
		days      int
		amount    float64
		points    int
	}{
		{name: "regular within grace period", priceCode: RegularMovie, days: 1, amount: 2, points: 1},
		{name: "regular at grace boundary", priceCode: RegularMovie, days: 2, amount: 2, points: 1},
		{name: "regular one day late", priceCode: RegularMovie, days: 3, amount: 3.5, points: 1},
		{name: "regular two days late", priceCode: RegularMovie, days: 4, amount: 5, points: 1},
		{name: "childrens within grace period", priceCode: ChildrensMovie, days: 1, amount: 1.5, points: 1},
		{name: "childrens at grace boundary", priceCode: ChildrensMovie, days: 3, amount: 1.5, points: 1},
		{name: "childrens one day late", priceCode: ChildrensMovie, days: 4, amount: 3, points: 1},
		{name: "childrens two days late", priceCode: ChildrensMovie, days: 5, amount: 4.5, points: 1},
		{name: "new release single day", priceCode: NewRelease, days: 1, amount: 3, points: 1},
		{name: "new release two days earns bonus point", priceCode: NewRelease, days: 2, amount: 6, points: 2},
		{name: "new release three days", priceCode: NewRelease, days: 3, amount: 9, points: 2},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			rental := &Rental{
				Movie:      &Movie{Title: "irrelevant", PriceCode: test.priceCode},
				DaysRented: test.days,
			}
			if got := rental.Amount(); got != test.amount {
				t.Errorf("Amount: got %v, want %v", got, test.amount)
			}
			if got := rental.Points(); got != test.points {
				t.Errorf("Points: got %v, want %v", got, test.points)
			}
		})
	}
}

func TestCustomerStatement(t *testing.T) {
	customer := NewCustomer("Fred")
	customer.Add(&Rental{Movie: &Movie{Title: "The Cell", PriceCode: NewRelease}, DaysRented: 3})
	customer.Add(&Rental{Movie: &Movie{Title: "The Tigger Movie", PriceCode: ChildrensMovie}, DaysRented: 3})

	want := "Rental Record for Fred\n" +
		"\tThe Cell\t9\n" +
		"\tThe Tigger Movie\t1.5\n" +
		"You owed 10.5\n" +
		"You earned 3 frequent renter points\n"
	if got := customer.Statement(); got != want {
		t.Errorf("Got: %s\nWant: %s", got, want)
	}
}
