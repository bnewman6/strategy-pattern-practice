package shipping

import "strategy-pattern-practice/internal/domain"

// ExpressShipping implements faster delivery (2–3 business days).
type ExpressShipping struct{}

// TODO [PATTERN]: Implement Name to return "Express".
func (e *ExpressShipping) Name() string {
	return "" // TODO [PATTERN]: Return "Express"
}

// TODO [PATTERN]: Implement Calculate to satisfy ShippingStrategy.
//
// TODO [BUSINESS]: Implement Express shipping pricing:
//   - Base rate: $12.00
//   - Per kg: $1.00
//   - Per 1000 cm³ volume: $0.02
//   - Estimated days: 2–3 business days (use 3 as default)
func (e *ExpressShipping) Calculate(order domain.Order) (domain.Quote, error) {
	// TODO [BUSINESS]: Apply formula: 12.00 + (order.WeightKg * 1.00) + (volume/1000 * 0.02)
	return domain.Quote{}, nil // Replace with actual implementation
}
