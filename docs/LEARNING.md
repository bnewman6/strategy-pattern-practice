# Learning Structure

This project is designed as a two-phase learning experience for the Strategy pattern in Go.

---

## Phase 1: Shipping Strategy (Guided)

**Your work:** Implement the context (`QuoteService`) and the shipping strategy implementations (`StandardShipping`, `ExpressShipping`, `OvernightShipping`, `InternationalShipping`).

**What you have:**

- Project setup, domain models, CLI skeleton
- `ShippingStrategy` interface defined
- Placeholder files with **TODO [PATTERN]** and **TODO [BUSINESS]** comments

**What to implement:**

1. **Context (QuoteService):** Replace the `panic` calls in `NewQuoteService` and `Calculate` with your implementation
2. **Strategies:** Implement `Name()` and `Calculate()` in each shipping strategy file, following the TODO comments for both pattern and business logic

**Reference:** `docs/ARCHITECTURE.md` for pricing formulas and structure

---

## Phase 2: Export Strategy (From Scratch)

**Your work:** Create the Export strategy interface, implementations (JSON, CSV, XML), add it to the context, and wire it up in the CLI.

**What you have:**

- Only `docs/LEARNING_EXPORT_STRATEGY.md` with higher-level steps

**What to create:**

- Interface, implementations, context integration, CLI wiring—all from scratch

---

## Labeled TODOs

- **TODO [PATTERN]:** Implements the Strategy pattern (interface satisfaction, delegation, dependency injection)
- **TODO [BUSINESS]:** Implements domain logic (pricing, formulas, rules)
