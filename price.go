package videostore

type Price interface {
	Charge(daysRented int) float64
	FrequentRenterPoints(daysRented int) int
}

type regularPrice struct{}

func (this regularPrice) Charge(daysRented int) (result float64) {
	result = 2
	if daysRented >= 3 {
		result += float64(daysRented-2) * 1.5
	}
	return result
}

func (this regularPrice) FrequentRenterPoints(daysRented int) int {
	return 1
}

type childrensPrice struct{}

func (this childrensPrice) Charge(daysRented int) (result float64) {
	result = 1.5
	if daysRented >= 4 {
		result += float64(daysRented-3) * 1.5
	}
	return result
}

func (this childrensPrice) FrequentRenterPoints(daysRented int) int {
	return 1
}

type newReleasePrice struct{}

func (this newReleasePrice) Charge(daysRented int) float64 {
	return float64(daysRented) * 3
}

func (this newReleasePrice) FrequentRenterPoints(daysRented int) (result int) {
	result = 1
	if daysRented > 1 {
		result = 2
	}
	return result
}

// mutate4go-manifest-begin
// {"version":1,"tested_at":"2026-07-08T15:18:33-06:00","module_hash":"d0f610b5ce40c3ca67ad7e2bc5145b7799745aabd4cf0289e880c49fd520c801","functions":[{"id":"func/regularPrice.Charge","name":"regularPrice.Charge","line":10,"end_line":16,"hash":"8bf3bce5b04125c00b8209ac8b84e0a7db91fd39f660fad0ff1baada5885e8d0"},{"id":"func/regularPrice.FrequentRenterPoints","name":"regularPrice.FrequentRenterPoints","line":18,"end_line":20,"hash":"70520a7ee4092d7d7b1385396cd94673622840710fc18ccab04d8d98b882bd61"},{"id":"func/childrensPrice.Charge","name":"childrensPrice.Charge","line":24,"end_line":30,"hash":"33e366f1dd63679e24b5ec92d02612c84607836407a555445ad139a01800a584"},{"id":"func/childrensPrice.FrequentRenterPoints","name":"childrensPrice.FrequentRenterPoints","line":32,"end_line":34,"hash":"c0030df4a54ddfdbc4b037e12b6af7f7b961cfe7cb17c124f8e91471a3479b21"},{"id":"func/newReleasePrice.Charge","name":"newReleasePrice.Charge","line":38,"end_line":40,"hash":"91d5446697aa544fcb388ba9a9a02c46bc52b0aeb05198e67bb592b7a99e240a"},{"id":"func/newReleasePrice.FrequentRenterPoints","name":"newReleasePrice.FrequentRenterPoints","line":42,"end_line":48,"hash":"aef9c1e3d0161e43a48b654ed4387536857b4fcfd778b9d972cc052958ee8c31"}]}
// mutate4go-manifest-end
