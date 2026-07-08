package videostore

import "testing"

func TestMovie_Charge(t *testing.T) {
	cases := []struct {
		name       string
		priceCode  PriceCode
		daysRented int
		want       float64
	}{
		{"regular one day", RegularMovie, 1, 2.0},
		{"regular two days (boundary)", RegularMovie, 2, 2.0},
		{"regular three days", RegularMovie, 3, 3.5},
		{"regular four days", RegularMovie, 4, 5.0},

		{"new release one day", NewRelease, 1, 3.0},
		{"new release two days", NewRelease, 2, 6.0},
		{"new release three days", NewRelease, 3, 9.0},

		{"childrens two days", ChildrensMovie, 2, 1.5},
		{"childrens three days (boundary)", ChildrensMovie, 3, 1.5},
		{"childrens four days", ChildrensMovie, 4, 3.0},
		{"childrens five days", ChildrensMovie, 5, 4.5},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			movie := &Movie{Title: "irrelevant", PriceCode: test.priceCode}

			if got := movie.Charge(test.daysRented); got != test.want {
				t.Errorf("Charge(%d) = %v, want %v", test.daysRented, got, test.want)
			}
		})
	}
}

func TestMovie_FrequentRenterPoints(t *testing.T) {
	cases := []struct {
		name       string
		priceCode  PriceCode
		daysRented int
		want       int
	}{
		{"regular one day", RegularMovie, 1, 1},
		{"regular many days", RegularMovie, 10, 1},

		{"childrens one day", ChildrensMovie, 1, 1},
		{"childrens many days", ChildrensMovie, 10, 1},

		{"new release one day (boundary)", NewRelease, 1, 1},
		{"new release two days", NewRelease, 2, 2},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			movie := &Movie{Title: "irrelevant", PriceCode: test.priceCode}

			if got := movie.FrequentRenterPoints(test.daysRented); got != test.want {
				t.Errorf("FrequentRenterPoints(%d) = %v, want %v", test.daysRented, got, test.want)
			}
		})
	}
}
