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

func (this *Rental) Amount() float64 {
	switch this.Movie.PriceCode {
	case RegularMovie:
		return 2 + 1.5*float64(max(0, this.DaysRented-2))
	case ChildrensMovie:
		return 1.5 + 1.5*float64(max(0, this.DaysRented-3))
	case NewRelease:
		return float64(3 * this.DaysRented)
	default:
		panic(fmt.Sprintf("unknown price code: %d", this.Movie.PriceCode))
	}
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

func (this *Customer) Add(rental *Rental) {
	this.rentals = append(this.rentals, rental)
}

func (this *Customer) Statement() string {
	total := 0.0
	points := 0
	result := new(strings.Builder)
	fmt.Fprintf(result, "Rental Record for %s\n", this.name)
	for _, rental := range this.rentals {
		amount := rental.Amount()
		total += amount
		points += rental.Points()
		fmt.Fprintf(result, "\t%s\t%v\n", rental.Movie.Title, amount)
	}
	fmt.Fprintf(result, "You owed %v\n", total)
	fmt.Fprintf(result, "You earned %d frequent renter points\n", points)
	return result.String()
}

// mutate4go-manifest-begin
// {"version":1,"tested_at":"2026-07-09T13:24:15-06:00","module_hash":"240c711421e6d608e59891393c8031ce35cb01f92c4497f3104b0523a4ded1af","functions":[{"id":"func/Rental.Amount","name":"Rental.Amount","line":26,"end_line":37,"hash":"3bc35d12b04f0626198868eeb1f018ae9b0e679a25f5de173c42f2aa46a7914b"},{"id":"func/Rental.Points","name":"Rental.Points","line":39,"end_line":44,"hash":"e5d722cb1b4f9adbcad6e9785c8466539d619564fba98342e39c3c1570d28275"},{"id":"func/Customer.Add","name":"Customer.Add","line":51,"end_line":53,"hash":"9a8271fd13a00613ec59a60fb5d09b5d14382c52c534982ddb653113aa9ec73d"},{"id":"func/Customer.Statement","name":"Customer.Statement","line":55,"end_line":69,"hash":"b239b2a1a2ae0d91131a428ec237521e323f81f3afe1f5ae8a66dd70ddfb79ca"}]}
// mutate4go-manifest-end
