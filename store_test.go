package videostore

import "testing"

func rent(title string, code PriceCode, days int) *Rental {
	return &Rental{Movie: &Movie{Title: title, PriceCode: code}, DaysRented: days}
}

func TestStatement(t *testing.T) {
	tests := []struct {
		name    string
		rentals []*Rental
		want    string
	}{
		{
			name:    "no rentals",
			rentals: nil,
			want:    "Rental Record for Fred\nYou owed 0\nYou earned 0 frequent renter points\n",
		},
		{
			name:    "new release rented one day earns no bonus point",
			rentals: []*Rental{rent("The Cell", NewRelease, 1)},
			want:    "Rental Record for Fred\n\tThe Cell\t3\nYou owed 3\nYou earned 1 frequent renter points\n",
		},
		{
			name:    "new release rented multiple days earns a bonus point",
			rentals: []*Rental{rent("The Cell", NewRelease, 3)},
			want:    "Rental Record for Fred\n\tThe Cell\t9\nYou owed 9\nYou earned 2 frequent renter points\n",
		},
		{
			name:    "regular below extra-day threshold",
			rentals: []*Rental{rent("Plan 9 from Outer Space", RegularMovie, 1)},
			want:    "Rental Record for Fred\n\tPlan 9 from Outer Space\t2\nYou owed 2\nYou earned 1 frequent renter points\n",
		},
		{
			name:    "regular at extra-day threshold",
			rentals: []*Rental{rent("8 1/2", RegularMovie, 2)},
			want:    "Rental Record for Fred\n\t8 1/2\t2\nYou owed 2\nYou earned 1 frequent renter points\n",
		},
		{
			name:    "regular above extra-day threshold",
			rentals: []*Rental{rent("Eraserhead", RegularMovie, 3)},
			want:    "Rental Record for Fred\n\tEraserhead\t3.5\nYou owed 3.5\nYou earned 1 frequent renter points\n",
		},
		{
			name:    "childrens at extra-day threshold",
			rentals: []*Rental{rent("The Tigger Movie", ChildrensMovie, 3)},
			want:    "Rental Record for Fred\n\tThe Tigger Movie\t1.5\nYou owed 1.5\nYou earned 1 frequent renter points\n",
		},
		{
			name:    "childrens above extra-day threshold",
			rentals: []*Rental{rent("The Tigger Movie", ChildrensMovie, 4)},
			want:    "Rental Record for Fred\n\tThe Tigger Movie\t3\nYou owed 3\nYou earned 1 frequent renter points\n",
		},
		{
			name: "multiple rentals accumulate totals and points",
			rentals: []*Rental{
				rent("Eraserhead", RegularMovie, 3),
				rent("The Cell", NewRelease, 3),
			},
			want: "Rental Record for Fred\n\tEraserhead\t3.5\n\tThe Cell\t9\nYou owed 12.5\nYou earned 3 frequent renter points\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			customer := &Customer{name: "Fred"}
			for _, rental := range tt.rentals {
				customer.Add(rental)
			}
			if got := customer.Statement(); got != tt.want {
				t.Errorf("\n got: %q\nwant: %q", got, tt.want)
			}
		})
	}
}
