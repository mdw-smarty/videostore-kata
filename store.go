package videostore

import "fmt"

type PriceCode int

const (
	RegularMovie PriceCode = iota
	ChildrensMovie
	NewRelease
)

// priceRule describes how a price code is charged. The amount owed for a
// rental is base + max(0, DaysRented-freeDays) * perExtraDay, and a rental
// earns a bonus frequent-renter point when earnsBonus is set and it is kept
// beyond the first day.
type priceRule struct {
	base        float64
	freeDays    int
	perExtraDay float64
	earnsBonus  bool
}

func ruleFor(code PriceCode) priceRule {
	switch code {
	case ChildrensMovie:
		return priceRule{base: 1.5, freeDays: 3, perExtraDay: 1.5}
	case NewRelease:
		return priceRule{base: 0, freeDays: 0, perExtraDay: 3, earnsBonus: true}
	default:
		return priceRule{base: 2, freeDays: 2, perExtraDay: 1.5}
	}
}

type Movie struct {
	Title     string
	PriceCode PriceCode
}

type Rental struct {
	Movie      *Movie
	DaysRented int
}

func (r *Rental) amount() float64 {
	rule := ruleFor(r.Movie.PriceCode)
	extraDays := max(0, r.DaysRented-rule.freeDays)
	return rule.base + float64(extraDays)*rule.perExtraDay
}

func (r *Rental) points() int {
	rule := ruleFor(r.Movie.PriceCode)
	if rule.earnsBonus && r.DaysRented > 1 {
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
	result := fmt.Sprintf("Rental Record for %s\n", c.name)

	total := 0.0
	points := 0
	for _, r := range c.rentals {
		amt := r.amount()
		total += amt
		points += r.points()
		result += fmt.Sprintf("\t%s\t%v\n", r.Movie.Title, amt)
	}

	result += fmt.Sprintf("You owed %v\n", total)
	result += fmt.Sprintf("You earned %d frequent renter points\n", points)
	return result
}
