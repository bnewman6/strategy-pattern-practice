# Technical Architecture Document

## Order & Shipping Quote Export Service

**Version:** 0.1  
**Status:** Draft  
**Last Updated:** February 1, 2026

---

## 1. Overview

This document describes the technical design for the Order & Shipping Quote Export Service. The architecture centers on the **Strategy behavioral pattern** to support interchangeable shipping calculation and data export algorithms.

---

## 2. Design Principles

- **Strategy pattern** for shipping and export logic
- **Interfaces over implementations** to enable swapping strategies without changing callers
- **Single responsibility**: each strategy does one thing
- **Open/closed**: easy to add new strategies without modifying existing code

---

## 3. Architecture Diagram

```
┌─────────────────────────────────────────────────────────────────────┐
│                         CLI / Entry Point                           │
│  (parses args, builds Order, selects strategies, invokes service)   │
└─────────────────────────────────────────────────────────────────────┘
                                    │
                                    ▼
┌─────────────────────────────────────────────────────────────────────┐
│                    QuoteService (Context)                           │
│  - shippingStrategy: ShippingStrategy                               │
│  - exportStrategy: ExportStrategy                                   │
│  - CalculateAndExport(order) → output                               │
└─────────────────────────────────────────────────────────────────────┘
                    │                               │
                    ▼                               ▼
┌───────────────────────────────┐    ┌────────────────────────────────┐
│   ShippingStrategy (interface)│    │   ExportStrategy (interface)   │
│   - Calculate(order) → Quote  │    │   - Export(OrderQuote) → []byte│
└───────────────────────────────┘    └────────────────────────────────┘
                    │                               │
        ┌───────────┼───────────┐       ┌───────────┼───────────┐
        ▼           ▼           ▼       ▼           ▼           ▼
   Standard    Express   Overnight   JSON       CSV        XML
   International                      (impl)     (impl)     (impl)
```

---

## 4. Data Models

### 4.1 Order

Represents the input to a shipping calculation.

```go
type Order struct {
    ID          string  // unique identifier
    Origin      Address // pickup location
    Destination Address // delivery location
    WeightKg    float64 // weight in kilograms
    LengthCm    float64 // length in centimeters
    WidthCm     float64 // width in centimeters
    HeightCm    float64 // height in centimeters
}

type Address struct {
    Street   string
    City     string
    State    string
    Postal   string
    Country  string
}
```

### 4.2 Quote

Result of a shipping calculation.

```go
type Quote struct {
    Cost             float64    // total cost (e.g., in USD)
    Currency         string     // e.g., "USD"
    EstimatedDays    int        // business days to delivery
    Method           string     // e.g., "Standard", "Express"
    CarrierReference string     // optional carrier-specific reference
}
```

### 4.3 OrderQuote

Combined order + quote for export.

```go
type OrderQuote struct {
    Order Order
    Quote Quote
}
```

---

## 5. Strategy Interfaces

### 5.1 ShippingStrategy

```go
type ShippingStrategy interface {
    Calculate(order Order) (Quote, error)
    Name() string // e.g., "Standard", "Express"
}
```

**Implementations:**

- `StandardShipping`
- `ExpressShipping`
- `OvernightShipping`
- `InternationalShipping`

### 5.2 ExportStrategy

```go
type ExportStrategy interface {
    Export(orderQuote OrderQuote) ([]byte, error)
    Format() string // e.g., "json", "csv", "xml"
}
```

**Implementations:**

- `JSONExport`
- `CSVExport`
- `XMLExport`

---

## 6. Service (Context)

The `QuoteService` holds references to both strategies and orchestrates the workflow:

```go
type QuoteService struct {
    shippingStrategy ShippingStrategy
    exportStrategy   ExportStrategy
}

func (s *QuoteService) CalculateAndExport(order Order) ([]byte, error) {
    quote, err := s.shippingStrategy.Calculate(order)
    if err != nil {
        return nil, err
    }
    return s.exportStrategy.Export(OrderQuote{Order: order, Quote: quote})
}

// Constructor allows injecting strategies
func NewQuoteService(shipping ShippingStrategy, export ExportStrategy) *QuoteService {
    return &QuoteService{
        shippingStrategy: shipping,
        exportStrategy:   export,
    }
}
```

---

## 7. Project Structure

```
strategy-pattern-practice/
├── cmd/
│   └── quote-cli/           # CLI entry point
│       └── main.go
├── internal/
│   ├── domain/              # Data models (Order, Quote, OrderQuote, Address)
│   │   └── order.go
│   ├── shipping/            # Shipping strategies
│   │   ├── strategy.go      # ShippingStrategy interface
│   │   ├── standard.go
│   │   ├── express.go
│   │   ├── overnight.go
│   │   └── international.go
│   ├── export/              # Export strategies
│   │   ├── strategy.go      # ExportStrategy interface
│   │   ├── json.go
│   │   ├── csv.go
│   │   └── xml.go
│   └── service/             # QuoteService (context)
│       └── quote.go
├── docs/
│   ├── PRODUCT.md
│   └── ARCHITECTURE.md
├── go.mod
├── go.sum
└── README.md
```

---

## 8. Shipping Strategy Pricing Logic (Simplified)

For learning purposes, use simplified mock pricing. Real systems would call carrier APIs.

| Strategy      | Base (USD) | Per kg | Per 1000 cm³ | Min days | Max days |
| ------------- | ---------- | ------ | ------------ | -------- | -------- |
| Standard      | 5.00       | 0.50   | 0.01         | 5        | 7        |
| Express       | 12.00      | 1.00   | 0.02         | 2        | 3        |
| Overnight     | 25.00      | 2.50   | 0.05         | 1        | 1        |
| International | 15.00      | 2.00   | 0.03         | 7        | 14       |

Formula: `cost = base + (weightKg * perKg) + (volumeCm3 / 1000 * perVolume)`

---

## 9. CLI Interface (Proposed)

```bash
# Basic usage
./quote-cli --origin "New York, NY" --dest "Los Angeles, CA" --weight 5 --format json

# With dimensions
./quote-cli --origin "New York, NY" --dest "Los Angeles, CA" --weight 5 \
  --length 30 --width 20 --height 15 --shipping express --format csv

# Help
./quote-cli --help
```

**Flags:**

- `--origin` / `-o`: Origin address (simplified: city, state or full)
- `--dest` / `-d`: Destination address
- `--weight` / `-w`: Weight in kg (required)
- `--length`, `--width`, `--height`: Dimensions in cm (optional, default 1)
- `--shipping` / `-s`: Shipping strategy: standard, express, overnight, international (default: standard)
- `--format` / `-f`: Export format: json, csv, xml (default: json)

---

## 10. Extensibility

### Adding a New Shipping Strategy

1. Create `internal/shipping/newstrategy.go`
2. Implement `ShippingStrategy` interface
3. Register in CLI strategy selector (or a strategy registry if added)

### Adding a New Export Format

1. Create `internal/export/newformat.go`
2. Implement `ExportStrategy` interface
3. Register in CLI format selector

No changes needed to `QuoteService`, `Order`, or existing strategies.

---

## 11. Dependencies

- **Standard library only** for v0.1 (encoding/json, encoding/csv, encoding/xml, flag)
- Consider adding `cobra` or `urfave/cli` for richer CLI UX (optional)
- No external APIs or databases

---

## 12. Testing Strategy

- **Unit tests** for each shipping strategy (given order → expected quote)
- **Unit tests** for each export strategy (given OrderQuote → valid output, round-trip where applicable)
- **Integration test** for QuoteService with various strategy combinations
- **Table-driven tests** in Go where appropriate
