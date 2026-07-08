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

// priceRule is the data behind a PriceCode. A rental's charge is
// base + dailyRate*max(0, daysRented-freeDays); an extra frequent-renter
// point is earned when a bonus-eligible movie is rented beyond bonusThreshold.
type priceRule struct {
	base           float64
	freeDays       int
	dailyRate      float64
	bonusEligible  bool
	bonusThreshold int
}

func ruleFor(code PriceCode) priceRule {
	switch code {
	case ChildrensMovie:
		return priceRule{base: 1.5, freeDays: 3, dailyRate: 1.5}
	case NewRelease:
		return priceRule{base: 0, freeDays: 0, dailyRate: 3, bonusEligible: true, bonusThreshold: 1}
	default:
		return priceRule{base: 2, freeDays: 2, dailyRate: 1.5}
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

func (this *Rental) Charge() float64 {
	rule := ruleFor(this.Movie.PriceCode)
	extraDays := max(0, this.DaysRented-rule.freeDays)
	return rule.base + float64(extraDays)*rule.dailyRate
}

func (this *Rental) Points() (result int) {
	result = 1
	rule := ruleFor(this.Movie.PriceCode)
	if rule.bonusEligible && this.DaysRented > rule.bonusThreshold {
		result++
	}
	return result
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
	var builder strings.Builder
	fmt.Fprintf(&builder, "Rental Record for %s\n", this.name)
	for _, rental := range this.rentals {
		fmt.Fprintf(&builder, "\t%s\t%v\n", rental.Movie.Title, rental.Charge())
	}
	fmt.Fprintf(&builder, "You owed %v\n", this.TotalCharge())
	fmt.Fprintf(&builder, "You earned %d frequent renter points\n", this.TotalPoints())
	return builder.String()
}

func sum[T int | float64](rentals []*Rental, value func(*Rental) T) (result T) {
	for _, rental := range rentals {
		result += value(rental)
	}
	return result
}

// mutate4go-manifest-begin
// {"version":1,"tested_at":"2026-07-08T16:08:47-06:00","module_hash":"7441410573ba1c10f2fd447fdf20d6f63b3629610b67612d38c8922480b6838a","functions":[{"id":"func/ruleFor","name":"ruleFor","line":27,"end_line":36,"hash":"16f993ab165496e4ec4866ceb0377b768467bb56800e0fd89eef05808572c760"},{"id":"func/Rental.Charge","name":"Rental.Charge","line":48,"end_line":52,"hash":"b1abf5a36b4db7f73327b47baef713dc658532f761c093bb24d021c50c095542"},{"id":"func/Rental.Points","name":"Rental.Points","line":54,"end_line":61,"hash":"ddb97639733fcf21cf126fb885a83fb898f1bbb4ac19e8b87e7fe78f8e336345"},{"id":"func/Customer.Add","name":"Customer.Add","line":68,"end_line":70,"hash":"9a8271fd13a00613ec59a60fb5d09b5d14382c52c534982ddb653113aa9ec73d"},{"id":"func/Customer.TotalCharge","name":"Customer.TotalCharge","line":72,"end_line":74,"hash":"cebcf1aa7f38c1cd692f8d43390dc28a5b733384ca2cbe02bf47d509c0e423d4"},{"id":"func/Customer.TotalPoints","name":"Customer.TotalPoints","line":76,"end_line":78,"hash":"f4e05dd9aeab39711a349073291c1f06dda0dbdfd24e2ee5a742fda07baf38e9"},{"id":"func/Customer.Statement","name":"Customer.Statement","line":80,"end_line":89,"hash":"29127ac455738ca5810df1901c107a6f5efb64d9663d5d5bfb648f279b0e6f66"},{"id":"func/sum","name":"sum","line":91,"end_line":96,"hash":"af4374ec893a09b94c8a925e149d611ee0d24bfbc1d952e5f24fd9fe3bda46e1"}]}
// mutate4go-manifest-end
