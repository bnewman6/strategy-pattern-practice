# Learning Guide: Export Strategy (Phase 2)

This document guides you through implementing the **Export Strategy** from scratch. Unlike Phase 1 (Shipping), there are no scaffold files or TODO comments. You will create the interface, implementations, and wiring yourself.

---

## Prerequisites

- Phase 1 (Shipping strategy) complete and working
- Familiarity with `QuoteService`, `domain.OrderQuote`, and how the CLI uses them

---

## Steps

### 1. Define the ExportStrategy interface

- Create `internal/export/strategy.go` (or your preferred location)
- Define an interface with two methods:
  - `Export(orderQuote domain.OrderQuote) ([]byte, error)` — serializes the order quote to bytes
  - `Format() string` — returns the format name (e.g., `"json"`, `"csv"`, `"xml"`)
- Reference `docs/ARCHITECTURE.md` for the contract

### 2. Implement the concrete strategies

Create one file per format. Each implements `ExportStrategy`.

- **JSON**: `internal/export/json.go` — use `encoding/json`
- **CSV**: `internal/export/csv.go` — use `encoding/csv` (tabular format; decide how to flatten `OrderQuote`)
- **XML**: `internal/export/xml.go` — use `encoding/xml`

Each implementation must satisfy the interface and produce valid output for its format.

### 3. Add the ExportStrategy to the context

- Open `internal/service/quote.go`
- Add a field to hold the `ExportStrategy`
- Update `NewQuoteService` to accept both `ShippingStrategy` and `ExportStrategy`
- Add a `CalculateAndExport(order) ([]byte, error)` method that:
  1. Calls the shipping strategy to get a quote
  2. Builds an `OrderQuote`
  3. Delegates to the export strategy to serialize it
  4. Returns the bytes

### 4. Wire it up in the CLI

- Open `cmd/quote-cli/main.go`
- Add a `--format` flag (json, csv, xml)
- Create a strategy selector (similar to the shipping selector)
- Replace the inline `json.MarshalIndent` with a call to `QuoteService.CalculateAndExport`
- Pass both shipping and export strategies into `NewQuoteService`

### 5. Test

- Run the CLI with each format and verify output:
  - `--format json` → valid JSON
  - `--format csv` → valid CSV
  - `--format xml` → valid XML

---

## Hints

- The context (`QuoteService`) now holds _two_ strategies. The pattern scales the same way: add a field, inject via constructor, delegate when needed.
- For CSV, consider what a single row looks like. You may need to flatten `Order` and `Quote` into columns.
- Use `encoding/json.MarshalIndent` for readable JSON; plain `Marshal` for compact.

---

## Success Criteria

- [ ] `ExportStrategy` interface defined
- [ ] JSON, CSV, and XML implementations created
- [ ] `QuoteService` accepts and uses both strategies
- [ ] CLI supports `--format` and outputs correctly for each format
- [ ] No hardcoded JSON in the CLI—all export logic goes through the strategy
