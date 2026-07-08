package videostore

import (
	"fmt"
	"strconv"
)

type PriceCode int

const (
	RegularMovie PriceCode = iota
	ChildrensMovie
	NewRelease
)

type Movie struct {
	Title     string
	PriceCode PriceCode
}

type Rental struct {
	Movie      *Movie
	DaysRented int
}

func (this *Rental) Amount() float64 {
	switch this.Movie.PriceCode {
	case NewRelease:
		return float64(this.DaysRented * 3)
	case ChildrensMovie:
		return 1.5 + lateFee(this.DaysRented, 3)
	default:
		return 2 + lateFee(this.DaysRented, 2)
	}
}

func lateFee(daysRented, gracePeriod int) float64 {
	return 1.5 * float64(max(0, daysRented-gracePeriod))
}

func (this *Rental) Points() int {
	if this.Movie.PriceCode == NewRelease && this.DaysRented > 1 {
		return 2
	}
	return 1
}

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

func (this *Customer) TotalAmount() float64 {
	return sumRentals(this.rentals, (*Rental).Amount)
}

func (this *Customer) TotalPoints() int {
	return sumRentals(this.rentals, (*Rental).Points)
}

func sumRentals[T int | float64](rentals []*Rental, value func(*Rental) T) (result T) {
	for _, rental := range rentals {
		result += value(rental)
	}
	return result
}

func (this *Customer) Statement() string {
	result := "Rental Record for " + this.name + "\n"
	for _, rental := range this.rentals {
		result += "\t" + rental.Movie.Title + "\t" + fmt.Sprint(rental.Amount()) + "\n"
	}
	result += "You owed " + fmt.Sprint(this.TotalAmount()) + "\n"
	result += "You earned " + strconv.Itoa(this.TotalPoints()) + " frequent renter points\n"
	return result
}

// mutate4go-manifest-begin
// {"version":1,"tested_at":"2026-07-08T16:20:31-06:00","module_hash":"7e9ec40b5e73d835bbbbd50ec1703c672cfb8f5195786c0ad097659f0a01a659","functions":[{"id":"func/Rental.Amount","name":"Rental.Amount","line":26,"end_line":35,"hash":"c5058a03c55f020dfe964a1ea733a65034d50273191a3ec85d5b922e7e8c0af5"},{"id":"func/lateFee","name":"lateFee","line":37,"end_line":39,"hash":"e86ed5ab4135dadb7ef4047240aac3974abfebd2f65e1c7e05da8b6b2aa41d5a"},{"id":"func/Rental.Points","name":"Rental.Points","line":41,"end_line":46,"hash":"e5d722cb1b4f9adbcad6e9785c8466539d619564fba98342e39c3c1570d28275"},{"id":"func/NewCustomer","name":"NewCustomer","line":53,"end_line":55,"hash":"1e1172ea4b98df84a0d049a2fa5a812f0c770f317df8df0b7d4882142890ccce"},{"id":"func/Customer.Add","name":"Customer.Add","line":57,"end_line":59,"hash":"9a8271fd13a00613ec59a60fb5d09b5d14382c52c534982ddb653113aa9ec73d"},{"id":"func/Customer.TotalAmount","name":"Customer.TotalAmount","line":61,"end_line":63,"hash":"278de1a687981b4edf05b7980c54ed51d77edc86ee447dc8b3a9c5f59bfff8a8"},{"id":"func/Customer.TotalPoints","name":"Customer.TotalPoints","line":65,"end_line":67,"hash":"a901f592e602d05aff73e1ed29a4954d37949d50fba293da75d8081a884942e9"},{"id":"func/sumRentals","name":"sumRentals","line":69,"end_line":74,"hash":"a465b7f740a1ebb7332e5761a6c082b7eb3ceba7428e0af23a8085483ac5f374"},{"id":"func/Customer.Statement","name":"Customer.Statement","line":76,"end_line":84,"hash":"1c43692be9886b4dafedf83664c04948688f8386f04d2689f858e25e04f63c20"}]}
// mutate4go-manifest-end
