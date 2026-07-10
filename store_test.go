package videostore

import "testing"

// Single-rental statements exercise every price code on both sides of its
// free-day boundary, pinning down each charge amount and frequent-renter point
// total independently.
func TestSingleRentalStatement(t *testing.T) {
	cases := []struct {
		name      string
		title     string
		priceCode PriceCode
		days      int
		want      string
	}{
		{
			name: "regular within base", title: "Eraserhead", priceCode: RegularMovie, days: 2,
			want: "Rental Record for Fred\n\tEraserhead\t2\nYou owed 2\nYou earned 1 frequent renter points\n",
		},
		{
			name: "regular over base", title: "Eraserhead", priceCode: RegularMovie, days: 4,
			want: "Rental Record for Fred\n\tEraserhead\t5\nYou owed 5\nYou earned 1 frequent renter points\n",
		},
		{
			name: "childrens within base", title: "The Tigger Movie", priceCode: ChildrensMovie, days: 3,
			want: "Rental Record for Fred\n\tThe Tigger Movie\t1.5\nYou owed 1.5\nYou earned 1 frequent renter points\n",
		},
		{
			name: "childrens over base", title: "The Tigger Movie", priceCode: ChildrensMovie, days: 5,
			want: "Rental Record for Fred\n\tThe Tigger Movie\t4.5\nYou owed 4.5\nYou earned 1 frequent renter points\n",
		},
		{
			name: "new release single day", title: "The Cell", priceCode: NewRelease, days: 1,
			want: "Rental Record for Fred\n\tThe Cell\t3\nYou owed 3\nYou earned 1 frequent renter points\n",
		},
		{
			name: "new release multi day", title: "The Cell", priceCode: NewRelease, days: 3,
			want: "Rental Record for Fred\n\tThe Cell\t9\nYou owed 9\nYou earned 2 frequent renter points\n",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			customer := &Customer{name: "Fred"}
			customer.Add(&Rental{&Movie{c.title, c.priceCode}, c.days})

			if got := customer.Statement(); got != c.want {
				t.Errorf("\nGot:  %q\nWant: %q", got, c.want)
			}
		})
	}
}

// A multi-rental statement proves charges and points accumulate across lines.
func TestMultipleRentalStatement(t *testing.T) {
	customer := &Customer{name: "Fred"}
	customer.Add(&Rental{&Movie{"Plan 9 from Outer Space", RegularMovie}, 1})
	customer.Add(&Rental{&Movie{"The Cell", NewRelease}, 3})
	customer.Add(&Rental{&Movie{"The Tigger Movie", ChildrensMovie}, 5})

	want := "Rental Record for Fred\n" +
		"\tPlan 9 from Outer Space\t2\n" +
		"\tThe Cell\t9\n" +
		"\tThe Tigger Movie\t4.5\n" +
		"You owed 15.5\n" +
		"You earned 4 frequent renter points\n"

	if got := customer.Statement(); got != want {
		t.Errorf("\nGot:  %q\nWant: %q", got, want)
	}
}

// A customer with no rentals produces only the header and totals.
func TestEmptyStatement(t *testing.T) {
	customer := &Customer{name: "Fred"}

	want := "Rental Record for Fred\nYou owed 0\nYou earned 0 frequent renter points\n"
	if got := customer.Statement(); got != want {
		t.Errorf("\nGot:  %q\nWant: %q", got, want)
	}
}
