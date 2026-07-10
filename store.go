package videostore

import (
	"fmt"
	"strings"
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

type Customer struct {
	name    string
	rentals []*Rental
}

func (c *Customer) Add(rental *Rental) {
	c.rentals = append(c.rentals, rental)
}

func (c *Customer) Statement() string {
	var out strings.Builder
	fmt.Fprintf(&out, "Rental Record for %s\n", c.name)

	total := 0.0
	points := 0
	for _, rental := range c.rentals {
		amount := rental.amount()
		fmt.Fprintf(&out, "\t%s\t%v\n", rental.Movie.Title, amount)
		total += amount
		points += rental.points()
	}

	fmt.Fprintf(&out, "You owed %v\n", total)
	fmt.Fprintf(&out, "You earned %d frequent renter points\n", points)
	return out.String()
}

// pricing describes how a movie's rental fee is computed: a flat base fee that
// covers includedDays, plus perExtraDay for every day rented beyond that.
type pricing struct {
	base         float64
	includedDays int
	perExtraDay  float64
}

func priceOf(code PriceCode) pricing {
	switch code {
	case NewRelease:
		return pricing{perExtraDay: 3}
	case ChildrensMovie:
		return pricing{base: 1.5, includedDays: 3, perExtraDay: 1.5}
	default: // RegularMovie
		return pricing{base: 2, includedDays: 2, perExtraDay: 1.5}
	}
}

func (r *Rental) amount() float64 {
	price := priceOf(r.Movie.PriceCode)
	extraDays := max(0.0, float64(r.DaysRented-price.includedDays))
	return price.base + price.perExtraDay*extraDays
}

func (r *Rental) points() int {
	if r.Movie.PriceCode == NewRelease && r.DaysRented > 1 {
		return 2
	}
	return 1
}
