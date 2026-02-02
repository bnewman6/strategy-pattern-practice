package shipping

import "strategy-pattern-practice/internal/domain"

// StandardShipping implements economy shipping (5–7 business days).
//
// TODO [PATTERN]: Ensure this type implements the ShippingStrategy interface.
// You must have both Calculate(order domain.Order) (domain.Quote, error) and Name() string.
// The compiler will verify this when you use *StandardShipping as a ShippingStrategy.
type StandardShipping struct{}

// TODO [PATTERN]: Implement Name to return the display name "Standard".
// This satisfies part of the ShippingStrategy interface.
func (s *StandardShipping) Name() string {
	return "" // TODO [PATTERN]: Return "Standard"
}

// TODO [PATTERN]: Implement Calculate to satisfy the ShippingStrategy interface.
// It receives an order and must return a domain.Quote (or error).
//
// TODO [BUSINESS]: Implement Standard shipping pricing:
//   - Base rate: $5.00
//   - Per kg: $0.50
//   - Per 1000 cm³ volume: $0.01
//   - Estimated days: 5–7 business days (use 6 as default, or compute from order)
//
// Formula: cost = base + (weightKg * perKg) + (volumeCm3 / 1000 * perVolume)
// Volume = LengthCm * WidthCm * HeightCm
func (s *StandardShipping) Calculate(order domain.Order) (domain.Quote, error) {
	// TODO [BUSINESS]: Calculate volume = order.LengthCm * order.WidthCm * order.HeightCm
	// TODO [BUSINESS]: Apply formula: 5.00 + (order.WeightKg * 0.50) + (volume/1000 * 0.01)
	// TODO [BUSINESS]: Build and return domain.Quote with Cost, Currency "USD", EstimatedDays 6, Method "Standard"
	return domain.Quote{}, nil // Replace with actual implementation
}
