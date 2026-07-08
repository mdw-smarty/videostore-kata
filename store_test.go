package videostore

import "testing"

func TestCustomerAdd(t *testing.T) {
	customer := &Customer{name: "Fred", rentals: nil}
	rental := &Rental{Movie: &Movie{Title: "The Cell", PriceCode: NewRelease}, DaysRented: 3}

	customer.Add(rental)

	if len(customer.rentals) != 1 || customer.rentals[0] != rental {
		t.Errorf("rentals = %v, want a single entry containing %v", customer.rentals, rental)
	}
}

func TestRentalChargeAndPointsDelegateToPricingForItsMovie(t *testing.T) {
	rental := &Rental{Movie: &Movie{Title: "The Cell", PriceCode: NewRelease}, DaysRented: 3}

	wantCharge := priceFor(NewRelease).Charge(3)
	wantPoints := priceFor(NewRelease).Points(3)

	if got := rental.Charge(); got != wantCharge {
		t.Errorf("Charge() = %v, want %v", got, wantCharge)
	}
	if got := rental.Points(); got != wantPoints {
		t.Errorf("Points() = %v, want %v", got, wantPoints)
	}
}

func TestStatementWithNoRentals(t *testing.T) {
	customer := &Customer{name: "Fred", rentals: nil}

	want := "Rental Record for Fred\n" +
		"You owed 0\n" +
		"You earned 0 frequent renter points\n"

	if got := customer.Statement(); got != want {
		t.Errorf("Got: %s\nWant: %s", got, want)
	}
}

func TestStatementFormatsHeaderPerRentalLineTotalAndPoints(t *testing.T) {
	customer := &Customer{name: "Fred", rentals: nil}
	customer.Add(&Rental{Movie: &Movie{Title: "The Cell", PriceCode: NewRelease}, DaysRented: 3})
	customer.Add(&Rental{Movie: &Movie{Title: "The Tigger Movie", PriceCode: ChildrensMovie}, DaysRented: 1})

	want := "Rental Record for Fred\n" +
		"\tThe Cell\t9\n" +
		"\tThe Tigger Movie\t1.5\n" +
		"You owed 10.5\n" +
		"You earned 3 frequent renter points\n"

	if got := customer.Statement(); got != want {
		t.Errorf("Got: %s\nWant: %s", got, want)
	}
}
