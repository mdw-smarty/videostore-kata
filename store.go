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

func (this *Rental) Charge() float64 {
	return priceFor(this.Movie.PriceCode).charge(this.DaysRented)
}

func (this *Rental) Points() int {
	return priceFor(this.Movie.PriceCode).points(this.DaysRented)
}

type Customer struct {
	name    string
	rentals []*Rental
}

func (this *Customer) Add(rental *Rental) {
	this.rentals = append(this.rentals, rental)
}

func (this *Customer) TotalCharge() float64 {
	return sum(this.rentals, (*Rental).Charge)
}

func (this *Customer) TotalPoints() int {
	return sum(this.rentals, (*Rental).Points)
}

func (this *Customer) Statement() string {
	var report strings.Builder
	fmt.Fprintf(&report, "Rental Record for %s\n", this.name)
	for _, rental := range this.rentals {
		fmt.Fprintf(&report, "\t%s\t%v\n", rental.Movie.Title, rental.Charge())
	}
	fmt.Fprintf(&report, "You owed %v\n", this.TotalCharge())
	fmt.Fprintf(&report, "You earned %d frequent renter points\n", this.TotalPoints())
	return report.String()
}

// price captures the business rules for a single category of movie rental.
type price interface {
	charge(days int) float64
	points(days int) int
}

func priceFor(code PriceCode) price {
	switch code {
	case NewRelease:
		return newReleasePrice{}
	case ChildrensMovie:
		return childrensPrice{}
	default:
		return regularPrice{}
	}
}

type regularPrice struct{}

func (this regularPrice) charge(days int) float64 {
	return 2 + lateFee(days, 2)
}

func (this regularPrice) points(days int) int {
	return 1
}

type childrensPrice struct{}

func (this childrensPrice) charge(days int) float64 {
	return 1.5 + lateFee(days, 3)
}

func (this childrensPrice) points(days int) int {
	return 1
}

type newReleasePrice struct{}

func (this newReleasePrice) charge(days int) float64 {
	return float64(days * 3)
}

func (this newReleasePrice) points(days int) int {
	if days > 1 {
		return 2
	}
	return 1
}

// lateFee charges $1.50 for each day rented beyond the allowed grace period.
func lateFee(days, allowed int) float64 {
	return float64(max(0, days-allowed)) * 1.5
}

func sum[T any, N int | float64](items []T, project func(T) N) (result N) {
	for _, item := range items {
		result += project(item)
	}
	return result
}
