package main

import (
	"fmt"
	"math/big"
	"net/http"

	x402middleware "github.com/coinbase/x402/go/pkg/http"
	"github.com/coinbase/x402/go/pkg/types"
)

func main() {
	// Create facilitator configuration for testnet
	facilitatorConfig := &types.FacilitatorConfig{
		URL: "http://localhost:3000",
	}

	// Create a mux for routing
	mux := http.NewServeMux()

	// Create the x402 payment middleware with standard library
	paymentMiddleware := x402middleware.PaymentMiddleware(
		big.NewFloat(0.001), // $0.001 USD
		"0x209693Bc6afc0C5328bA36FaF03C514EF312287C",
		x402middleware.WithFacilitatorConfig(facilitatorConfig),
		x402middleware.WithResource("http://localhost:4022/api/data"),
		x402middleware.WithDescription("Access premium data endpoint"),
	)

	// Protected endpoint that requires payment
	mux.HandleFunc("/api/data", paymentMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `{
			"data": "Premium content protected by x402",
			"timestamp": "%d",
			"method": "%s"
		}`, 1234567890, r.Method)
	})))

	// Free endpoint for comparison
	mux.HandleFunc("/api/free", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `{"message": "This endpoint is free!"}`)
	}))

	// Health check endpoint
	mux.HandleFunc("/health", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `{"status": "healthy"}`)
	}))

	// Start server
	fmt.Println("Starting standard library HTTP server with x402 payments on :4022")
	fmt.Println("- Free endpoint: http://localhost:4022/api/free")
	fmt.Println("- Protected endpoint (costs $0.001): http://localhost:4022/api/data")
	fmt.Println("- Health check: http://localhost:4022/health")

	if err := http.ListenAndServe(":4022", mux); err != nil {
		fmt.Printf("Error starting server: %v\n", err)
	}
}
