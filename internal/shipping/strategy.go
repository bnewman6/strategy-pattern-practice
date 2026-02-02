package shipping

import "strategy-pattern-practice/internal/domain"

// ShippingStrategy defines the interface for shipping calculation algorithms.
//
// In the Strategy pattern, this interface is the "strategy" contract. Different
// implementations (Standard, Express, Overnight, International) encapsulate
// different algorithms. The context (QuoteService) holds a ShippingStrategy
// and delegates to it without knowing the concrete type.
//
// TODO [PATTERN]: Study this interface. You will implement it in standard.go,
// express.go, overnight.go, and international.go. Each implementation must
// provide both Calculate and Name.
type ShippingStrategy interface {
	// Calculate computes the shipping quote for the given order.
	Calculate(order domain.Order) (domain.Quote, error)

	// Name returns the display name of this shipping method (e.g., "Standard", "Express").
	Name() string
}
