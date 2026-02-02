package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"strategy-pattern-practice/internal/domain"
	"strategy-pattern-practice/internal/service"
	"strategy-pattern-practice/internal/shipping"
)

func main() {
	origin := flag.String("origin", "", "Origin address (e.g., 'New York, NY')")
	dest := flag.String("dest", "", "Destination address (e.g., 'Los Angeles, CA')")
	weight := flag.Float64("weight", 0, "Weight in kg (required)")
	length := flag.Float64("length", 1, "Length in cm (default 1)")
	width := flag.Float64("width", 1, "Width in cm (default 1)")
	height := flag.Float64("height", 1, "Height in cm (default 1)")
	shippingMethod := flag.String("shipping", "standard", "Shipping method: standard, express, overnight, international")
	flag.Parse()

	if *origin == "" || *dest == "" || *weight <= 0 {
		flag.Usage()
		os.Exit(1)
	}

	// Build order from flags
	order := domain.Order{
		ID: "cli-1",
		Origin: domain.Address{
			City:   parseCity(*origin),
			State:  parseState(*origin),
			Country: "US",
		},
		Destination: domain.Address{
			City:   parseCity(*dest),
			State:  parseState(*dest),
			Country: "US",
		},
		WeightKg: *weight,
		LengthCm: *length,
		WidthCm:  *width,
		HeightCm: *height,
	}

	// Select shipping strategy based on flag
	var strategy shipping.ShippingStrategy
	switch strings.ToLower(*shippingMethod) {
	case "standard":
		strategy = &shipping.StandardShipping{}
	case "express":
		strategy = &shipping.ExpressShipping{}
	case "overnight":
		strategy = &shipping.OvernightShipping{}
	case "international":
		strategy = &shipping.InternationalShipping{}
	default:
		log.Fatalf("Unknown shipping method: %s", *shippingMethod)
	}

	// Create service with selected strategy (dependency injection)
	quoteSvc := service.NewQuoteService(strategy)

	// Calculate quote
	orderQuote, err := quoteSvc.Calculate(order)
	if err != nil {
		log.Fatalf("Failed to calculate quote: %v", err)
	}

	// Output as JSON for now (Export strategy will replace this in Phase 2)
	out, err := json.MarshalIndent(orderQuote, "", "  ")
	if err != nil {
		log.Fatalf("Failed to marshal output: %v", err)
	}
	fmt.Println(string(out))
}

func parseCity(addr string) string {
	parts := strings.SplitN(addr, ",", 2)
	if len(parts) > 0 {
		return strings.TrimSpace(parts[0])
	}
	return addr
}

func parseState(addr string) string {
	parts := strings.SplitN(addr, ",", 2)
	if len(parts) > 1 {
		return strings.TrimSpace(parts[1])
	}
	return ""
}
