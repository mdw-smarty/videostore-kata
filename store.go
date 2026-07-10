package videostore

import (
	"fmt"
	"strconv"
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

// priceScheme describes how a price code is charged: a flat base fee covers up
// to freeDays, then rate is charged per additional day. A new release models a
// pure per-day charge as base 0, freeDays 0, rate = the per-day price.
type priceScheme struct {
	base     float64
	freeDays int
	rate     float64
}

var priceSchemes map[PriceCode]priceScheme

func init() {
	priceSchemes = map[PriceCode]priceScheme{
		RegularMovie:   {base: 2, freeDays: 2, rate: 1.5},
		ChildrensMovie: {base: 1.5, freeDays: 3, rate: 1.5},
		NewRelease:     {base: 0, freeDays: 0, rate: 3},
	}
}

func (s priceScheme) charge(daysRented int) float64 {
	return s.base + float64(max(0, daysRented-s.freeDays))*s.rate
}

func (r *Rental) charge() float64 {
	return priceSchemes[r.Movie.PriceCode].charge(r.DaysRented)
}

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
	var b strings.Builder
	b.WriteString("Rental Record for " + c.name + "\n")

	total := 0.0
	points := 0
	for _, r := range c.rentals {
		charge := r.charge()
		total += charge
		points += r.points()
		b.WriteString("\t" + r.Movie.Title + "\t" + fmt.Sprint(charge) + "\n")
	}

	b.WriteString("You owed " + fmt.Sprint(total) + "\n")
	b.WriteString("You earned " + strconv.Itoa(points) + " frequent renter points\n")
	return b.String()
}
