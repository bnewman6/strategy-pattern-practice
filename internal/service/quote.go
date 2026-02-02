package service

import (
	"strategy-pattern-practice/internal/domain"
	"strategy-pattern-practice/internal/shipping"
)

// QuoteService is the "context" in the Strategy pattern.
//
// The context holds a reference to a strategy (ShippingStrategy) and delegates
// work to it. It does not know the concrete implementation—only the interface.
//
// TODO [PATTERN]: Add a field to hold the ShippingStrategy.
// (The field is declared below so the method signatures compile—replace the
// panic bodies with your implementation.)
type QuoteService struct {
	shippingStrategy shipping.ShippingStrategy
}

// TODO [PATTERN]: Implement the constructor. It should accept a ShippingStrategy,
// store it in the QuoteService, and return the service. This is dependency
// injection—the caller (CLI) chooses which strategy to use.
func NewQuoteService(shippingStrategy shipping.ShippingStrategy) *QuoteService {
	panic("TODO [PATTERN]: Implement - create and return a QuoteService with the injected strategy")
}

// TODO [PATTERN]: Implement Calculate. It should:
// 1. Delegate to s.shippingStrategy.Calculate(order)
// 2. Combine the order and quote into domain.OrderQuote
// 3. Return the OrderQuote (or error if calculation fails)
//
// The context never implements calculation logic—it always delegates to the strategy.
func (s *QuoteService) Calculate(order domain.Order) (domain.OrderQuote, error) {
	panic("TODO [PATTERN]: Implement - delegate to s.shippingStrategy.Calculate(order) and return OrderQuote")
}
