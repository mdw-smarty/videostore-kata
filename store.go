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

const (
	regularBaseAmount     = 2.0
	regularIncludedDays   = 2
	childrensBaseAmount   = 1.5
	childrensIncludedDays = 3
	extraDailyRate        = 1.5
	newReleaseDailyRate   = 3.0

	newReleaseBonusMinimumDays = 2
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
		return regularBaseAmount + extraDailyRate*this.daysBeyond(regularIncludedDays)
	case ChildrensMovie:
		return childrensBaseAmount + extraDailyRate*this.daysBeyond(childrensIncludedDays)
	case NewRelease:
		return newReleaseDailyRate * float64(this.DaysRented)
	default:
		panic(fmt.Sprintf("unknown price code: %d", this.Movie.PriceCode))
	}
}

func (this *Rental) daysBeyond(includedDays int) float64 {
	return float64(max(0, this.DaysRented-includedDays))
}

func (this *Rental) Points() int {
	const basePoints, newReleaseBonusPoints = 1, 1
	if this.Movie.PriceCode == NewRelease && this.DaysRented >= newReleaseBonusMinimumDays {
		return basePoints + newReleaseBonusPoints
	}
	return basePoints
}

type Customer struct {
	name    string
	rentals []*Rental
}

func (this *Customer) Add(rental *Rental) {
	this.rentals = append(this.rentals, rental)
}

func (this *Customer) TotalAmount() float64 {
	return sumRentals(this.rentals, (*Rental).Amount)
}

func (this *Customer) TotalPoints() int {
	return sumRentals(this.rentals, (*Rental).Points)
}

func sumRentals[T int | float64](rentals []*Rental, value func(*Rental) T) (result T) {
	for _, rental := range rentals {
		result += value(rental)
	}
	return result
}

func (this *Customer) Statement() string {
	result := new(strings.Builder)
	fmt.Fprintf(result, "Rental Record for %s\n", this.name)
	for _, rental := range this.rentals {
		fmt.Fprintf(result, "\t%s\t%v\n", rental.Movie.Title, rental.Amount())
	}
	fmt.Fprintf(result, "You owed %v\n", this.TotalAmount())
	fmt.Fprintf(result, "You earned %d frequent renter points\n", this.TotalPoints())
	return result.String()
}

// mutate4go-manifest-begin
// {"version":1,"tested_at":"2026-07-09T13:39:11-06:00","module_hash":"21879bd4883913c87c938ff8f93f660bcca0975d23ecdd0bc21dcc76819bbb33","functions":[{"id":"func/Rental.Amount","name":"Rental.Amount","line":37,"end_line":48,"hash":"7ebed5800af364db1dde194b24fc5ce6061291056724d389f8d72bd3d44e9c8f"},{"id":"func/Rental.daysBeyond","name":"Rental.daysBeyond","line":50,"end_line":52,"hash":"a9459436cba31fccbeed5e4a68d837693ba64b642bc9fd4c195ece666bf03386"},{"id":"func/Rental.Points","name":"Rental.Points","line":54,"end_line":60,"hash":"b859d8a77aaf7e1323101c4c422cc99ae7664d9ed04e6e99e95aad7641c0381d"},{"id":"func/Customer.Add","name":"Customer.Add","line":67,"end_line":69,"hash":"9a8271fd13a00613ec59a60fb5d09b5d14382c52c534982ddb653113aa9ec73d"},{"id":"func/Customer.TotalAmount","name":"Customer.TotalAmount","line":71,"end_line":73,"hash":"278de1a687981b4edf05b7980c54ed51d77edc86ee447dc8b3a9c5f59bfff8a8"},{"id":"func/Customer.TotalPoints","name":"Customer.TotalPoints","line":75,"end_line":77,"hash":"a901f592e602d05aff73e1ed29a4954d37949d50fba293da75d8081a884942e9"},{"id":"func/sumRentals","name":"sumRentals","line":79,"end_line":84,"hash":"a465b7f740a1ebb7332e5761a6c082b7eb3ceba7428e0af23a8085483ac5f374"},{"id":"func/Customer.Statement","name":"Customer.Statement","line":86,"end_line":95,"hash":"ebe7df5ccadea0027e11cfaa70457a447c05021a22339327a024f2294cf5c077"}]}
// mutate4go-manifest-end
