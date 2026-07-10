package videostore

import "testing"

func TestStatement(t *testing.T) {
	tests := []struct {
		name    string
		rentals []*Rental
		want    string
	}{
		{
			name:    "no rentals",
			rentals: nil,
			want: "Rental Record for Fred\n" +
				"You owed 0\n" +
				"You earned 0 frequent renter points\n",
		},
		{
			name: "regular movie within free days is charged the flat base",
			rentals: []*Rental{
				{&Movie{"Plan 9 from Outer Space", RegularMovie}, 1},
			},
			want: "Rental Record for Fred\n" +
				"\tPlan 9 from Outer Space\t2\n" +
				"You owed 2\n" +
				"You earned 1 frequent renter points\n",
		},
		{
			name: "regular movie at the free-day boundary is still the flat base",
			rentals: []*Rental{
				{&Movie{"8 1/2", RegularMovie}, 2},
			},
			want: "Rental Record for Fred\n" +
				"\t8 1/2\t2\n" +
				"You owed 2\n" +
				"You earned 1 frequent renter points\n",
		},
		{
			name: "regular movie beyond free days adds the daily rate",
			rentals: []*Rental{
				{&Movie{"Eraserhead", RegularMovie}, 3},
			},
			want: "Rental Record for Fred\n" +
				"\tEraserhead\t3.5\n" +
				"You owed 3.5\n" +
				"You earned 1 frequent renter points\n",
		},
		{
			name: "childrens movie at the free-day boundary is the flat base",
			rentals: []*Rental{
				{&Movie{"The Tigger Movie", ChildrensMovie}, 3},
			},
			want: "Rental Record for Fred\n" +
				"\tThe Tigger Movie\t1.5\n" +
				"You owed 1.5\n" +
				"You earned 1 frequent renter points\n",
		},
		{
			name: "childrens movie beyond free days adds the daily rate",
			rentals: []*Rental{
				{&Movie{"Dumbo", ChildrensMovie}, 4},
			},
			want: "Rental Record for Fred\n" +
				"\tDumbo\t3\n" +
				"You owed 3\n" +
				"You earned 1 frequent renter points\n",
		},
		{
			name: "new release for one day earns no bonus point",
			rentals: []*Rental{
				{&Movie{"The Cell", NewRelease}, 1},
			},
			want: "Rental Record for Fred\n" +
				"\tThe Cell\t3\n" +
				"You owed 3\n" +
				"You earned 1 frequent renter points\n",
		},
		{
			name: "new release beyond one day earns a bonus point",
			rentals: []*Rental{
				{&Movie{"The Cell", NewRelease}, 3},
			},
			want: "Rental Record for Fred\n" +
				"\tThe Cell\t9\n" +
				"You owed 9\n" +
				"You earned 2 frequent renter points\n",
		},
		{
			name: "multiple regular rentals accumulate charges and points",
			rentals: []*Rental{
				{&Movie{"Plan 9 from Outer Space", RegularMovie}, 1},
				{&Movie{"8 1/2", RegularMovie}, 2},
				{&Movie{"Eraserhead", RegularMovie}, 3},
			},
			want: "Rental Record for Fred\n" +
				"\tPlan 9 from Outer Space\t2\n" +
				"\t8 1/2\t2\n" +
				"\tEraserhead\t3.5\n" +
				"You owed 7.5\n" +
				"You earned 3 frequent renter points\n",
		},
		{
			name: "multiple new releases accumulate charges and bonus points",
			rentals: []*Rental{
				{&Movie{"The Cell", NewRelease}, 3},
				{&Movie{"The Tigger Movie", NewRelease}, 3},
			},
			want: "Rental Record for Fred\n" +
				"\tThe Cell\t9\n" +
				"\tThe Tigger Movie\t9\n" +
				"You owed 18\n" +
				"You earned 4 frequent renter points\n",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			customer := &Customer{name: "Fred"}
			for _, rental := range test.rentals {
				customer.Add(rental)
			}
			if got := customer.Statement(); got != test.want {
				t.Errorf("\ngot:  %q\nwant: %q", got, test.want)
			}
		})
	}
}
