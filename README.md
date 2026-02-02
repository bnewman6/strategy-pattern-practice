# Order & Shipping Quote Export Service

A Go learning project that demonstrates the **Strategy behavioral pattern** through an order and shipping quote export service.

## Purpose

This project provides hands-on experience with the Strategy pattern in Go—defining interfaces for interchangeable algorithms (shipping calculation, data export) and composing them in a clean, extensible way. The goal is to build confidence in recognizing and suggesting improvements for similar patterns in production services.

## What It Does

- **Calculates shipping quotes** for orders using different strategies: Standard, Express, Overnight, International
- **Exports the result** in multiple formats: JSON, CSV, XML
- **Runs as a CLI** that accepts order details and outputs quotes in the requested format

## Project Status

**Phase:** Phase 1 (Shipping) — scaffold ready for implementation  
**Current:** Project setup complete. Implement the context and shipping strategies (see [docs/LEARNING.md](docs/LEARNING.md)).

## Documentation

| Document                                                             | Description                                                  |
| -------------------------------------------------------------------- | ------------------------------------------------------------ |
| [docs/PRODUCT.md](docs/PRODUCT.md)                                   | Product requirements, user stories, features, scope          |
| [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md)                         | Technical design, interfaces, data models, project structure |
| [docs/LEARNING.md](docs/LEARNING.md)                                 | Two-phase learning structure (Shipping → Export)             |
| [docs/LEARNING_EXPORT_STRATEGY.md](docs/LEARNING_EXPORT_STRATEGY.md) | Phase 2: Steps to implement Export strategy from scratch     |

## Getting Started

_Implementation not yet started. After coding:_

```bash
# Build
go build -o quote-cli ./cmd/quote-cli

# Run
./quote-cli --origin "New York, NY" --dest "Los Angeles, CA" --weight 5 --format json
```

## License

MIT (or your preferred license)
