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

func (r *Rental) charge() float64 {
	switch r.Movie.PriceCode {
	case ChildrensMovie:
		return 1.5 + excess(r.DaysRented, 3)*1.5
	case NewRelease:
		return float64(r.DaysRented) * 3
	default: // RegularMovie
		return 2 + excess(r.DaysRented, 2)*1.5
	}
}

func (r *Rental) points() int {
	if r.Movie.PriceCode == NewRelease && r.DaysRented > 1 {
		return 2
	}
	return 1
}

// excess returns the number of rented days beyond threshold, never negative.
func excess(days, threshold int) float64 {
	return max(0.0, float64(days-threshold))
}

type Customer struct {
	name    string
	rentals []*Rental
}

func (c *Customer) Add(rental *Rental) {
	c.rentals = append(c.rentals, rental)
}

func (c *Customer) Statement() string {
	total := 0.0
	points := 0
	result := "Rental Record for " + c.name + "\n"

	for _, r := range c.rentals {
		amount := r.charge()
		result += "\t" + r.Movie.Title + "\t" + fmt.Sprint(amount) + "\n"
		total += amount
		points += r.points()
	}

	result += "You owed " + fmt.Sprint(total) + "\n"
	result += "You earned " + strconv.Itoa(points) + " frequent renter points\n"

	return result
}

// mutate4go-manifest-begin
// {"version":1,"tested_at":"2026-07-10T14:25:18-06:00","module_hash":"b1d4c7fde4e8be650018187e2eff208cd3965434dc9fcc24aaab0fd864300f89","functions":[{"id":"func/Rental.charge","name":"Rental.charge","line":26,"end_line":35,"hash":"c6a758e9577e6639172c07155e2c8bd9e3476842a7709998fa5122ae457863a6"},{"id":"func/Rental.points","name":"Rental.points","line":37,"end_line":42,"hash":"f56acbcf8df30c544a53297b9f577589dd4c84afa3ad075de905a6efc4f65aa2"},{"id":"func/excess","name":"excess","line":45,"end_line":47,"hash":"b0ffbcecaa0c86ca66befdaa371df7d3a9217c1a3b7bf7c5050d0d32bcbbd97a"},{"id":"func/Customer.Add","name":"Customer.Add","line":54,"end_line":56,"hash":"d93707af9fd6c329f8c1f977b6bee97493a79e0aeb8def963e245a0f31a0477d"},{"id":"func/Customer.Statement","name":"Customer.Statement","line":58,"end_line":74,"hash":"6252c760aaeca0d2841a229b4ae0ec1baec17651862569207f8f382fab05e7e2"}]}
// mutate4go-manifest-end
