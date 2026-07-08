package videostore

import (
	"fmt"
	"strconv"
)

type Customer struct {
	name    string
	rentals []*Rental
}

func NewCustomer(name string) *Customer {
	return &Customer{name: name}
}

func (this *Customer) Add(rental *Rental) {
	this.rentals = append(this.rentals, rental)
}

func (this *Customer) TotalCharge() float64 {
	return sumRentals(this.rentals, (*Rental).Charge)
}

func (this *Customer) TotalFrequentRenterPoints() int {
	return sumRentals(this.rentals, (*Rental).FrequentRenterPoints)
}

func sumRentals[T int | float64](rentals []*Rental, amount func(*Rental) T) (result T) {
	for _, rental := range rentals {
		result += amount(rental)
	}
	return result
}

func (this *Customer) Statement() (result string) {
	result = "Rental Record for " + this.name + "\n"
	for _, rental := range this.rentals {
		result += "\t" + rental.Movie.Title + "\t" + fmt.Sprint(rental.Charge()) + "\n"
	}
	result += "You owed " + fmt.Sprint(this.TotalCharge()) + "\n"
	result += "You earned " + strconv.Itoa(this.TotalFrequentRenterPoints()) + " frequent renter points\n"
	return result
}

// mutate4go-manifest-begin
// {"version":1,"tested_at":"2026-07-08T15:19:50-06:00","module_hash":"e4606e89c7b99a8d8a9f6ee212518d719731cde00d796098bd3fe1508332b24d","functions":[{"id":"func/NewCustomer","name":"NewCustomer","line":13,"end_line":15,"hash":"1e1172ea4b98df84a0d049a2fa5a812f0c770f317df8df0b7d4882142890ccce"},{"id":"func/Customer.Add","name":"Customer.Add","line":17,"end_line":19,"hash":"9a8271fd13a00613ec59a60fb5d09b5d14382c52c534982ddb653113aa9ec73d"},{"id":"func/Customer.TotalCharge","name":"Customer.TotalCharge","line":21,"end_line":23,"hash":"92fb17327443e21fb3c7f8206100a1f749e2bd5ef1e2094e36c35384f8cc177f"},{"id":"func/Customer.TotalFrequentRenterPoints","name":"Customer.TotalFrequentRenterPoints","line":25,"end_line":27,"hash":"1166bdaef9b8dd974572f1709c6339bb2b9a48fbc58fcb3c1675508851012672"},{"id":"func/sumRentals","name":"sumRentals","line":29,"end_line":34,"hash":"b57c26ab4faae14042adbd2e98bf193e3e820b2931f86fa81fadf6c43eea46c0"},{"id":"func/Customer.Statement","name":"Customer.Statement","line":36,"end_line":44,"hash":"b2954c7f2e89c4962deb0d2f9bb8eae71d9c2ffeb7d95b210cf5dc2331eb9382"}]}
// mutate4go-manifest-end
