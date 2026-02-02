package shipping

import "strategy-pattern-practice/internal/domain"

// OvernightShipping implements next-day delivery (1 business day).
type OvernightShipping struct{}

// TODO [PATTERN]: Implement Name to return "Overnight".
func (o *OvernightShipping) Name() string {
	return "" // TODO [PATTERN]: Return "Overnight"
}

// TODO [PATTERN]: Implement Calculate to satisfy ShippingStrategy.
//
// TODO [BUSINESS]: Implement Overnight shipping pricing:
//   - Base rate: $25.00
//   - Per kg: $2.50
//   - Per 1000 cm³ volume: $0.05
//   - Estimated days: 1 business day
func (o *OvernightShipping) Calculate(order domain.Order) (domain.Quote, error) {
	// TODO [BUSINESS]: Apply formula: 25.00 + (order.WeightKg * 2.50) + (volume/1000 * 0.05)
	return domain.Quote{}, nil // Replace with actual implementation
}
