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
	var result strings.Builder
	fmt.Fprintf(&result, "Rental Record for %s\n", c.name)
	total := 0.0
	points := 0
	for _, r := range c.rentals {
		amt := r.Movie.charge(r.DaysRented)
		points += r.Movie.frequentRenterPoints(r.DaysRented)
		fmt.Fprintf(&result, "\t%s\t%v\n", r.Movie.Title, amt)
		total += amt
	}
	fmt.Fprintf(&result, "You owed %v\n", total)
	fmt.Fprintf(&result, "You earned %d frequent renter points\n", points)
	return result.String()
}

func (m *Movie) charge(days int) float64 {
	var amt float64
	switch m.PriceCode {
	case RegularMovie:
		amt = tieredCharge(days, 3, 2.0)
	case NewRelease:
		amt = float64(days * 3)
	case ChildrensMovie:
		amt = tieredCharge(days, 4, 1.5)
	}
	return amt
}

func (m *Movie) frequentRenterPoints(days int) int {
	if m.PriceCode == NewRelease && days > 1 {
		return 2
	}
	return 1
}

func tieredCharge(days, threshold int, base float64) float64 {
	if days >= threshold {
		return base + float64(days-(threshold-1))*1.5
	}
	return base
}

// mutate4go-manifest-begin
// {"version":1,"tested_at":"2026-07-10T14:28:48-06:00","module_hash":"23d052d37133715aa4a7633cc09eed25b4cdd525e4ff1303ff4ed17d848437af","functions":[{"id":"func/Customer.Add","name":"Customer.Add","line":31,"end_line":33,"hash":"d93707af9fd6c329f8c1f977b6bee97493a79e0aeb8def963e245a0f31a0477d"},{"id":"func/Customer.Statement","name":"Customer.Statement","line":35,"end_line":49,"hash":"e5d4962353f3121c7c324f4c2d0dcd1b7fa7dc6d06661ab1c93c6b6cf578f70c"},{"id":"func/Movie.charge","name":"Movie.charge","line":51,"end_line":62,"hash":"11c03c29c07a04f0bfd861ad9b5f2ad3ccfac6bc0d2063d0fb5682613c8f7926"},{"id":"func/Movie.frequentRenterPoints","name":"Movie.frequentRenterPoints","line":64,"end_line":69,"hash":"61edf6e57f9e09fda457c46818a52db0c5d813efc914697b3b9dc26c1f634c95"},{"id":"func/tieredCharge","name":"tieredCharge","line":71,"end_line":76,"hash":"addd6239c853fbda9e0aefd6c7289d6aec8f4577d381302333345cf1e454876b"}]}
// mutate4go-manifest-end
