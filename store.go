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

type Customer struct {
	name    string
	rentals []*Rental
}

// priceRule expresses a price code's charge as a flat base plus a daily rate
// for every day rented beyond an allowance of free days, so all price codes
// share one formula instead of a bespoke branch each.
type priceRule struct {
	baseCharge float64
	freeDays   int
	dailyRate  float64
}

var priceRules = map[PriceCode]priceRule{
	RegularMovie:   {baseCharge: 2, freeDays: 2, dailyRate: 1.5},
	ChildrensMovie: {baseCharge: 1.5, freeDays: 3, dailyRate: 1.5},
	NewRelease:     {dailyRate: 3},
}

func (customer *Customer) Add(rental *Rental) {
	customer.rentals = append(customer.rentals, rental)
}

func (rental *Rental) charge() float64 {
	rule := priceRules[rental.Movie.PriceCode]
	billableDays := max(0, rental.DaysRented-rule.freeDays)
	return rule.baseCharge + float64(billableDays)*rule.dailyRate
}

func (rental *Rental) points() int {
	if rental.Movie.PriceCode == NewRelease && rental.DaysRented > 1 {
		return 2
	}
	return 1
}

func (customer *Customer) Statement() string {
	var report strings.Builder
	report.WriteString("Rental Record for " + customer.name + "\n")

	total := 0.0
	points := 0
	for _, rental := range customer.rentals {
		charge := rental.charge()
		total += charge
		points += rental.points()
		report.WriteString("\t" + rental.Movie.Title + "\t" + fmt.Sprint(charge) + "\n")
	}

	report.WriteString("You owed " + fmt.Sprint(total) + "\n")
	report.WriteString("You earned " + strconv.Itoa(points) + " frequent renter points\n")
	return report.String()
}
