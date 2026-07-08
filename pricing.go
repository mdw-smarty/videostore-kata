package videostore

type pricing interface {
	Charge(daysRented int) float64
	Points(daysRented int) int
}

func priceFor(code PriceCode) (result pricing) {
	switch code {
	case NewRelease:
		result = newReleasePricing{}
	case ChildrensMovie:
		result = flatRatePricing{base: 1.5, freeDays: 3, extraPerDay: 1.5}
	default:
		result = flatRatePricing{base: 2, freeDays: 2, extraPerDay: 1.5}
	}
	return result
}

type flatRatePricing struct {
	base        float64
	freeDays    int
	extraPerDay float64
}

func (this flatRatePricing) Charge(daysRented int) (result float64) {
	extraDays := max(0, daysRented-this.freeDays)
	result = this.base + float64(extraDays)*this.extraPerDay
	return result
}

func (this flatRatePricing) Points(daysRented int) (result int) {
	result = 1
	return result
}

type newReleasePricing struct{}

func (this newReleasePricing) Charge(daysRented int) (result float64) {
	result = float64(daysRented) * 3
	return result
}

func (this newReleasePricing) Points(daysRented int) (result int) {
	result = 1
	if daysRented > 1 {
		result = 2
	}
	return result
}

// mutate4go-manifest-begin
// {"version":1,"tested_at":"2026-07-08T15:51:27-06:00","module_hash":"fdb94abf39b13faef70b2aa1d27b69766eecb192446ff9b010035796424a2c2c","functions":[{"id":"func/priceFor","name":"priceFor","line":8,"end_line":18,"hash":"4a471f657bf23bcefcff188f05c1cfcc3178f96c552608306faf10c4f8d2468a"},{"id":"func/flatRatePricing.Charge","name":"flatRatePricing.Charge","line":26,"end_line":30,"hash":"058329d838c69c76b6de46ee3eb1a399c2f2501310058fc0cddec2e0bd11f57d"},{"id":"func/flatRatePricing.Points","name":"flatRatePricing.Points","line":32,"end_line":35,"hash":"0ec9b38d6d4b64179d320fa775e1a77014be98c4bd3671b7dbc61df863349520"},{"id":"func/newReleasePricing.Charge","name":"newReleasePricing.Charge","line":39,"end_line":42,"hash":"194bb58291079fe2d0f382a0cb676e201fa8c1b8e0c1d5e82f8b6e367f6546a7"},{"id":"func/newReleasePricing.Points","name":"newReleasePricing.Points","line":44,"end_line":50,"hash":"44bfb868900b720b766a0116eab4812e4311dc53c8fedc49c71998be39e3793c"}]}
// mutate4go-manifest-end
