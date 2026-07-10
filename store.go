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

// amount is the charge for this rental. Each price code has a base charge plus
// a per-day surcharge for days beyond an included allowance. Expressing the
// surcharge as max(0, DaysRented-allowance) avoids a boundary comparison whose
// two sides are indistinguishable (the surcharge is zero at the boundary).
func (r *Rental) amount() float64 {
	switch r.Movie.PriceCode {
	case NewRelease:
		return float64(r.DaysRented) * 3
	case ChildrensMovie:
		return 1.5 + float64(max(0, r.DaysRented-3))*1.5
	default: // RegularMovie
		return 2 + float64(max(0, r.DaysRented-2))*1.5
	}
}

// points is the frequent-renter credit for this rental: one point per rental,
// plus a bonus point for a new release kept more than a day.
func (r *Rental) points() int {
	if r.Movie.PriceCode == NewRelease && r.DaysRented > 1 {
		return 2
	}
	return 1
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
		amt := r.amount()
		result += "\t" + r.Movie.Title + "\t" + fmt.Sprint(amt) + "\n"
		total += amt
		points += r.points()
	}

	result += "You owed " + fmt.Sprint(total) + "\n"
	result += "You earned " + strconv.Itoa(points) + " frequent renter points\n"

	return result
}

// mutate4go-manifest-begin
// {"version":1,"tested_at":"2026-07-10T14:27:11-06:00","module_hash":"571ae99d60d6c52d2f778c7c49c5e4cb292e69789178685adcb486468ed8ad61","functions":[{"id":"func/Rental.amount","name":"Rental.amount","line":30,"end_line":39,"hash":"f1af60d3c9a6e1e97cd9006f89fcb9c1f4d8d0aac7af44719bc8626f529dc839"},{"id":"func/Rental.points","name":"Rental.points","line":43,"end_line":48,"hash":"f56acbcf8df30c544a53297b9f577589dd4c84afa3ad075de905a6efc4f65aa2"},{"id":"func/Customer.Add","name":"Customer.Add","line":55,"end_line":57,"hash":"d93707af9fd6c329f8c1f977b6bee97493a79e0aeb8def963e245a0f31a0477d"},{"id":"func/Customer.Statement","name":"Customer.Statement","line":59,"end_line":75,"hash":"dda3c87481cc947c60d7840aad6aa3ccf009178335a19ba3faa526d5816bdb2d"}]}
// mutate4go-manifest-end
