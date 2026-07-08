package videostore

import "testing"

func TestRental_Charge(t *testing.T) {
	rental := &Rental{Movie: &Movie{Title: "The Cell", PriceCode: NewRelease}, DaysRented: 3}

	if got, want := rental.Charge(), 9.0; got != want {
		t.Errorf("Charge() = %v, want %v", got, want)
	}
}

func TestRental_FrequentRenterPoints(t *testing.T) {
	rental := &Rental{Movie: &Movie{Title: "The Cell", PriceCode: NewRelease}, DaysRented: 3}

	if got, want := rental.FrequentRenterPoints(), 2; got != want {
		t.Errorf("FrequentRenterPoints() = %v, want %v", got, want)
	}
}
