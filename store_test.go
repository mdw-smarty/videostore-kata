package videostore

import "testing"

func TestRentalCharges(t *testing.T) {
	cases := []struct {
		name       string
		code       PriceCode
		days       int
		wantAmount float64
		wantPoints int
	}{
		{"regular below overage threshold", RegularMovie, 1, 2, 1},
		{"regular at overage threshold", RegularMovie, 2, 2, 1},
		{"regular above overage threshold", RegularMovie, 3, 3.5, 1},
		{"childrens below overage threshold", ChildrensMovie, 3, 1.5, 1},
		{"childrens above overage threshold", ChildrensMovie, 5, 4.5, 1},
		{"new release single day earns no bonus", NewRelease, 1, 3, 1},
		{"new release second day earns bonus", NewRelease, 2, 6, 2},
		{"new release multiple days", NewRelease, 3, 9, 2},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rental := &Rental{&Movie{"Any Title", c.code}, c.days}

			if got := rental.amount(); got != c.wantAmount {
				t.Errorf("amount() = %v, want %v", got, c.wantAmount)
			}
			if got := rental.points(); got != c.wantPoints {
				t.Errorf("points() = %d, want %d", got, c.wantPoints)
			}
		})
	}
}

func TestStatement(t *testing.T) {
	cases := []struct {
		name    string
		rentals []*Rental
		want    string
	}{
		{
			name:    "single new release",
			rentals: []*Rental{{&Movie{"The Cell", NewRelease}, 3}},
			want:    "Rental Record for Fred\n\tThe Cell\t9\nYou owed 9\nYou earned 2 frequent renter points\n",
		},
		{
			name: "two new releases accumulate charges and points",
			rentals: []*Rental{
				{&Movie{"The Cell", NewRelease}, 3},
				{&Movie{"The Tigger Movie", NewRelease}, 3},
			},
			want: "Rental Record for Fred\n\tThe Cell\t9\n\tThe Tigger Movie\t9\nYou owed 18\nYou earned 4 frequent renter points\n",
		},
		{
			name: "mixed price codes",
			rentals: []*Rental{
				{&Movie{"Plan 9 from Outer Space", RegularMovie}, 1},
				{&Movie{"8 1/2", RegularMovie}, 2},
				{&Movie{"Eraserhead", RegularMovie}, 3},
			},
			want: "Rental Record for Fred\n\tPlan 9 from Outer Space\t2\n\t8 1/2\t2\n\tEraserhead\t3.5\nYou owed 7.5\nYou earned 3 frequent renter points\n",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			customer := &Customer{name: "Fred"}
			for _, rental := range c.rentals {
				customer.Add(rental)
			}

			if got := customer.Statement(); got != c.want {
				t.Errorf("Statement() =\n%q\nwant\n%q", got, c.want)
			}
		})
	}
}
