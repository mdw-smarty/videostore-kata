package videostore

import "testing"

func TestCustomer_TotalChargeSumsAllRentals(t *testing.T) {
	customer := NewCustomer("Fred")

	if got, want := customer.TotalCharge(), 0.0; got != want {
		t.Errorf("TotalCharge() with no rentals = %v, want %v", got, want)
	}

	customer.Add(&Rental{Movie: &Movie{Title: "The Cell", PriceCode: NewRelease}, DaysRented: 3})
	customer.Add(&Rental{Movie: &Movie{Title: "Eraserhead", PriceCode: RegularMovie}, DaysRented: 3})

	if got, want := customer.TotalCharge(), 12.5; got != want {
		t.Errorf("TotalCharge() = %v, want %v", got, want)
	}
}

func TestCustomer_TotalFrequentRenterPointsSumsAllRentals(t *testing.T) {
	customer := NewCustomer("Fred")

	if got, want := customer.TotalFrequentRenterPoints(), 0; got != want {
		t.Errorf("TotalFrequentRenterPoints() with no rentals = %v, want %v", got, want)
	}

	customer.Add(&Rental{Movie: &Movie{Title: "The Cell", PriceCode: NewRelease}, DaysRented: 3})
	customer.Add(&Rental{Movie: &Movie{Title: "Eraserhead", PriceCode: RegularMovie}, DaysRented: 3})

	if got, want := customer.TotalFrequentRenterPoints(), 3; got != want {
		t.Errorf("TotalFrequentRenterPoints() = %v, want %v", got, want)
	}
}

func TestCustomer_Statement(t *testing.T) {
	customer := NewCustomer("Fred")
	customer.Add(&Rental{Movie: &Movie{Title: "The Cell", PriceCode: NewRelease}, DaysRented: 3})

	want := "Rental Record for Fred\n\tThe Cell\t9\nYou owed 9\nYou earned 2 frequent renter points\n"
	if got := customer.Statement(); got != want {
		t.Errorf("Statement() =\n%s\nwant:\n%s", got, want)
	}
}

func TestCustomer_StatementMultipleRentals(t *testing.T) {
	customer := NewCustomer("Fred")
	customer.Add(&Rental{Movie: &Movie{Title: "The Cell", PriceCode: NewRelease}, DaysRented: 3})
	customer.Add(&Rental{Movie: &Movie{Title: "The Tigger Movie", PriceCode: NewRelease}, DaysRented: 3})

	want := "Rental Record for Fred\n\tThe Cell\t9\n\tThe Tigger Movie\t9\nYou owed 18\nYou earned 4 frequent renter points\n"
	if got := customer.Statement(); got != want {
		t.Errorf("Statement() =\n%s\nwant:\n%s", got, want)
	}
}
