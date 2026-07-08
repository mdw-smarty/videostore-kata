package videostore

type Rental struct {
	Movie      *Movie
	DaysRented int
}

func (this *Rental) Charge() float64 {
	return this.Movie.Charge(this.DaysRented)
}

func (this *Rental) FrequentRenterPoints() int {
	return this.Movie.FrequentRenterPoints(this.DaysRented)
}
