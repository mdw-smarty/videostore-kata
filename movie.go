package videostore

type PriceCode int

const (
	RegularMovie PriceCode = iota
	ChildrensMovie
	NewRelease
)

var prices = map[PriceCode]Price{
	RegularMovie:   regularPrice{},
	ChildrensMovie: childrensPrice{},
	NewRelease:     newReleasePrice{},
}

type Movie struct {
	Title     string
	PriceCode PriceCode
}

func (this *Movie) Charge(daysRented int) float64 {
	return prices[this.PriceCode].Charge(daysRented)
}

func (this *Movie) FrequentRenterPoints(daysRented int) int {
	return prices[this.PriceCode].FrequentRenterPoints(daysRented)
}
