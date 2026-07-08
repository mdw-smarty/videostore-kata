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

func (this *Rental) Charge() (result float64) {
	result = priceFor(this.Movie.PriceCode).Charge(this.DaysRented)
	return result
}

func (this *Rental) Points() (result int) {
	result = priceFor(this.Movie.PriceCode).Points(this.DaysRented)
	return result
}

type Customer struct {
	name    string
	rentals []*Rental
}

func (this *Customer) Add(rental *Rental) {
	this.rentals = append(this.rentals, rental)
}

func (this *Customer) Statement() (result string) {
	total := 0.0
	points := 0
	result = "Rental Record for " + this.name + "\n"

	for _, rental := range this.rentals {
		amount := rental.Charge()
		points += rental.Points()
		result += "\t" + rental.Movie.Title + "\t" + fmt.Sprint(amount) + "\n"
		total += amount
	}

	result += "You owed " + fmt.Sprint(total) + "\n"
	result += "You earned " + strconv.Itoa(points) + " frequent renter points\n"

	return result
}

// mutate4go-manifest-begin
// {"version":1,"tested_at":"2026-07-08T15:51:20-06:00","module_hash":"563372fd50156855b3375c8a734e4a56a8b5539f9b34bd1901041ea0388cd915","functions":[{"id":"func/Rental.Charge","name":"Rental.Charge","line":26,"end_line":29,"hash":"2ac6cdeedf7d13826bedbcadae03383d8f961a70baa5b9d38fdfa91185ec9ea1"},{"id":"func/Rental.Points","name":"Rental.Points","line":31,"end_line":34,"hash":"a26ce8c8a8c56bea4c8b9c213cac9131f667b5b328183974c6b20661223d3e8c"},{"id":"func/Customer.Add","name":"Customer.Add","line":41,"end_line":43,"hash":"9a8271fd13a00613ec59a60fb5d09b5d14382c52c534982ddb653113aa9ec73d"},{"id":"func/Customer.Statement","name":"Customer.Statement","line":45,"end_line":61,"hash":"1d6f6ede2260c46728364a63186bf0f7777459356f54b180a0b8a34393bbc6c2"}]}
// mutate4go-manifest-end
