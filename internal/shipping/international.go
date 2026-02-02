package shipping

import "strategy-pattern-practice/internal/domain"

// InternationalShipping implements cross-border shipping (7–14 business days).
type InternationalShipping struct{}

// TODO [PATTERN]: Implement Name to return "International".
func (i *InternationalShipping) Name() string {
	return "" // TODO [PATTERN]: Return "International"
}

// TODO [PATTERN]: Implement Calculate to satisfy ShippingStrategy.
//
// TODO [BUSINESS]: Implement International shipping pricing:
//   - Base rate: $15.00
//   - Per kg: $2.00
//   - Per 1000 cm³ volume: $0.03
//   - Estimated days: 7–14 business days (use 10 as default)
func (i *InternationalShipping) Calculate(order domain.Order) (domain.Quote, error) {
	// TODO [BUSINESS]: Apply formula: 15.00 + (order.WeightKg * 2.00) + (volume/1000 * 0.03)
	return domain.Quote{}, nil // Replace with actual implementation
}
