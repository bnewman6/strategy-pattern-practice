package domain

// Address represents a physical location for origin or destination.
type Address struct {
	Street  string
	City    string
	State   string
	Postal  string
	Country string
}

// Order represents the input to a shipping calculation.
type Order struct {
	ID          string
	Origin      Address
	Destination Address
	WeightKg    float64
	LengthCm    float64
	WidthCm     float64
	HeightCm    float64
}

// Quote is the result of a shipping calculation.
type Quote struct {
	Cost             float64
	Currency         string
	EstimatedDays    int
	Method           string
	CarrierReference string
}

// OrderQuote combines an order with its calculated quote for export.
type OrderQuote struct {
	Order Order
	Quote Quote
}
