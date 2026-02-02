# Product Requirements Document

## Order & Shipping Quote Export Service

**Version:** 0.1  
**Status:** Draft  
**Last Updated:** February 1, 2026

---

## 1. Overview

The Order & Shipping Quote Export Service is a Go application that calculates shipping costs for orders and exports the resulting data in multiple formats. It demonstrates the **Strategy behavioral pattern** through two interchangeable strategy families: shipping calculation methods and data export formats.

### Purpose

This is a **learning project** designed to build hands-on experience with the Strategy pattern in Go, with the goal of making confident suggestions for improvements in production services that use similar patterns.

---

## 2. Goals

- **Learn** the Strategy pattern through implementation in Go
- **Practice** defining interfaces, implementing interchangeable algorithms, and composing strategies
- **Build** something practical enough to discuss in the context of real-world services
- **Document** design decisions and patterns for future reference

---

## 3. User Stories

### As a developer integrating with this service

- I want to calculate shipping costs for an order using different shipping methods (Standard, Express, Overnight, International) so that I can show accurate pricing to users
- I want to export order data with shipping quotes in JSON format so that I can consume it from a REST API or frontend
- I want to export order data with shipping quotes in CSV format so that I can import it into spreadsheets or accounting systems
- I want to export order data with shipping quotes in XML format so that I can integrate with legacy or EDI systems

### As a user running the CLI

- I want to provide order details (e.g., origin, destination, weight, dimensions) and receive a shipping quote so that I can make informed decisions
- I want to specify the output format (JSON, CSV, XML) so that I can use the output in my preferred tooling

---

## 4. Features

### 4.1 Shipping Calculation Strategies

| Strategy          | Description                         | Typical Use Case            |
| ----------------- | ----------------------------------- | --------------------------- |
| **Standard**      | Economy shipping, 5–7 business days | Low-cost, non-urgent orders |
| **Express**       | Faster delivery, 2–3 business days  | Time-sensitive orders       |
| **Overnight**     | Next-day delivery                   | Urgent orders               |
| **International** | Cross-border shipping               | Orders to other countries   |

Each strategy has its own pricing logic (e.g., base rate + per-unit charges).

### 4.2 Export / Serialization Strategies

| Strategy | Description                   | Typical Use Case               |
| -------- | ----------------------------- | ------------------------------ |
| **JSON** | Structured, human-readable    | APIs, modern integrations      |
| **CSV**  | Tabular, spreadsheet-friendly | Reports, accounting, analytics |
| **XML**  | Tag-based, widely supported   | Legacy systems, EDI, SOAP      |

### 4.3 Core Workflow

1. Accept an **order** (or list of orders) with: origin, destination, weight, dimensions
2. Apply a **shipping strategy** to calculate cost and estimated delivery
3. Apply an **export strategy** to serialize the result (order + shipping quote)
4. Output the serialized data (stdout, file, or API response)

---

## 5. Scope

### In Scope (v0.1)

- CLI that accepts order input and outputs quotes in the requested format
- Four shipping strategies: Standard, Express, Overnight, International
- Three export strategies: JSON, CSV, XML
- Clear separation of concerns via Strategy pattern
- Basic validation of order input

### Out of Scope (for now)

- Persistent storage (database)
- REST API (may add later)
- Real carrier integrations (use simplified/mock pricing logic)
- Authentication, rate limiting, or production hardening
- Web UI

---

## 6. Success Criteria

- [ ] All four shipping strategies are implemented and produce distinct quotes
- [ ] All three export strategies correctly serialize the same order + quote data
- [ ] The service is easy to extend with new shipping methods or export formats
- [ ] The Strategy pattern usage is clear and well-documented in code
- [ ] The project runs successfully via a simple CLI command

---

## 7. Terminology

| Term                  | Definition                                                                 |
| --------------------- | -------------------------------------------------------------------------- |
| **Order**             | A request for shipping, containing origin, destination, weight, dimensions |
| **Quote**             | The calculated shipping cost and estimated delivery for an order           |
| **Shipping Strategy** | An algorithm that calculates a quote given order details                   |
| **Export Strategy**   | An algorithm that serializes order + quote data to a format                |
