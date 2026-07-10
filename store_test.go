package videostore

import "testing"

func TestStatement(t *testing.T) {
	tests := []struct {
		name    string
		rentals []*Rental
		want    string
	}{
		{
			name:    "new release kept several days earns a bonus point",
			rentals: []*Rental{{&Movie{"The Cell", NewRelease}, 3}},
			want:    "Rental Record for Fred\n\tThe Cell\t9\nYou owed 9\nYou earned 2 frequent renter points\n",
		},
		{
			name:    "new release kept one day earns no bonus point",
			rentals: []*Rental{{&Movie{"The Cell", NewRelease}, 1}},
			want:    "Rental Record for Fred\n\tThe Cell\t3\nYou owed 3\nYou earned 1 frequent renter points\n",
		},
		{
			name:    "regular movie within its included days",
			rentals: []*Rental{{&Movie{"Plan 9 from Outer Space", RegularMovie}, 1}},
			want:    "Rental Record for Fred\n\tPlan 9 from Outer Space\t2\nYou owed 2\nYou earned 1 frequent renter points\n",
		},
		{
			name:    "regular movie at its included-days boundary",
			rentals: []*Rental{{&Movie{"8 1/2", RegularMovie}, 2}},
			want:    "Rental Record for Fred\n\t8 1/2\t2\nYou owed 2\nYou earned 1 frequent renter points\n",
		},
		{
			name:    "regular movie past its included days is surcharged",
			rentals: []*Rental{{&Movie{"Eraserhead", RegularMovie}, 3}},
			want:    "Rental Record for Fred\n\tEraserhead\t3.5\nYou owed 3.5\nYou earned 1 frequent renter points\n",
		},
		{
			name:    "childrens movie at its included-days boundary",
			rentals: []*Rental{{&Movie{"The Tigger Movie", ChildrensMovie}, 3}},
			want:    "Rental Record for Fred\n\tThe Tigger Movie\t1.5\nYou owed 1.5\nYou earned 1 frequent renter points\n",
		},
		{
			name:    "childrens movie past its included days is surcharged",
			rentals: []*Rental{{&Movie{"The Tigger Movie", ChildrensMovie}, 4}},
			want:    "Rental Record for Fred\n\tThe Tigger Movie\t3\nYou owed 3\nYou earned 1 frequent renter points\n",
		},
		{
			name: "multiple new releases accumulate charges and bonus points",
			rentals: []*Rental{
				{&Movie{"The Cell", NewRelease}, 3},
				{&Movie{"The Tigger Movie", NewRelease}, 3},
			},
			want: "Rental Record for Fred\n\tThe Cell\t9\n\tThe Tigger Movie\t9\nYou owed 18\nYou earned 4 frequent renter points\n",
		},
		{
			name: "multiple regular movies accumulate charges without bonus points",
			rentals: []*Rental{
				{&Movie{"Plan 9 from Outer Space", RegularMovie}, 1},
				{&Movie{"8 1/2", RegularMovie}, 2},
				{&Movie{"Eraserhead", RegularMovie}, 3},
			},
			want: "Rental Record for Fred\n\tPlan 9 from Outer Space\t2\n\t8 1/2\t2\n\tEraserhead\t3.5\nYou owed 7.5\nYou earned 3 frequent renter points\n",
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
