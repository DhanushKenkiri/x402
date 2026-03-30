# HTTP Middleware Example

This example demonstrates how to use the x402 payment protocol with Go's standard `net/http` library instead of a web framework like Gin.

## Features

- ✅ Minimal dependencies - only uses Go standard library
- ✅ Compatible with any `net/http` middleware
- ✅ Easy integration with existing HTTP services
- ✅ Full payment requirement handling
- ✅ Production-ready error handling

## Getting Started

### Prerequisites

- Go 1.18+
- x402 facilitator running (e.g., `http://localhost:3000`)

### Run the Example

```bash
# From this directory
go run main.go
```

The server will start on `:4022` with these endpoints:
- `GET /health` - Health check (always free)
- `GET /api/free` - Free endpoint (no payment required)
- `GET /api/data` - Protected endpoint (costs $0.001 USDC)

### Test the Endpoints

```bash
# Free endpoint - works immediately
curl http://localhost:4022/api/free

# Protected endpoint - returns 402 Payment Required
curl -i http://localhost:4022/api/data

# Health check
curl http://localhost:4022/health
```

## Understanding the Code

### 1. Create Middleware

```go
paymentMiddleware := x402middleware.PaymentMiddleware(
	big.NewFloat(0.001),                         // Price in USD
	"0x209693Bc6afc0C5328bA36FaF03C514EF312287C", // Receiver address
	x402middleware.WithFacilitatorConfig(facilitatorConfig),
	x402middleware.WithResource("http://localhost:4022/api/data"),
	x402middleware.WithDescription("Access premium data endpoint"),
)
```

### 2. Apply to Routes

```go
mux.HandleFunc("/api/data", paymentMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	// Your handler code
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"data": "premium content"}`)
})))
```

### 3. Key Features

- **Chainable:** Middleware returns a `http.Handler` that wraps your handler
- **Compatible:** Works with standard library routing or multiplexers
- **Configurable:** Same configuration options as Gin version
- **Transparent:** Automatically handles payment negotiation

## Configuration

### Environment Variables

```bash
# Facilitator URL
export X402_FACILITATOR_URL="http://localhost:3000"

# Receiver wallet address  
export X402_RECEIVER_ADDRESS="0x209693Bc6afc0C5328bA36FaF03C514EF312287C"

# Use testnet (base-sepolia)
export X402_TESTNET="true"
```

### Configuration in Code

```go
facilitatorConfig := &types.FacilitatorConfig{
	URL:     "http://localhost:3000",
	Testnet: true,
}

middleware := x402middleware.PaymentMiddleware(
	amount,
	address,
	x402middleware.WithFacilitatorConfig(facilitatorConfig),
	// ... additional options
)
```

## Common Patterns

### Multiple Protected Routes

```go
// Create middleware once
protectedMiddleware := x402middleware.PaymentMiddleware(...)

// Apply to multiple routes
mux.HandleFunc("/api/data", protectedMiddleware(dataHandler))
mux.HandleFunc("/api/premium", protectedMiddleware(premiumHandler))
```

### Mixed Free and Protected

```go
// Free routes
mux.HandleFunc("/api/free", freeHandler)
mux.HandleFunc("/health", healthHandler)

// Protected route
mux.HandleFunc("/api/premium", protectedMiddleware(premiumHandler))
```

### Conditional Protection

```go
func conditionallyProtected(w http.ResponseWriter, r *http.Request) {
	if shouldRequirePayment(r) {
		// Wrap with middleware
		protectedMiddleware(http.HandlerFunc(serve)).ServeHTTP(w, r)
	} else {
		// Serve without payment
		serve(w, r)
	}
}
```

## Error Handling

The middleware automatically handles:

- **402 Payment Required** - Returns payment requirements header
- **400 Bad Request** - Invalid payment payload
- **403 Forbidden** - Payment verification failed
- **500 Server Error** - Facilitator or blockchain error

Client errors are automatically returned to the requesting client.

## Comparison: net/http vs Gin

| Feature | net/http | Gin |
|---------|----------|-----|
| Dependencies | None | Gin framework |
| Setup | Simple | Straightforward |
| Performance | Excellent | Excellent |
| Middleware | Manual chaining | Automatic |
| Best For | Simple APIs | Complex apps |
| Learning Curve | Minimal | Low |

**Use net/http when:**
- Minimizing dependencies
- Building simple, focused services
- Integrating with existing http.Handler code

**Use Gin when:**
- Building complex applications
- Need routing, validation, etc.
- Want convenience features

## Next Steps

- Review [Standard Library x402 Integration Guide](../../docs/go-integration-guide.md)
- Check [x402 Specification](../../specs/x402-specification.md)
- Try the [Client Example](../client/README.md) to consume x402 APIs
- Explore other [Examples](../)

## Resources

- [net/http Documentation](https://golang.org/pkg/net/http/)
- [x402 Go Package](../)
- [Coinbase Developer Platform](https://portal.cdp.coinbase.com/)

## Issues or Questions?

- Check [Troubleshooting Guide](../../docs/troubleshooting.md)
- Open a [GitHub Issue](../../issues)
- See [Contributing Guidelines](../../CONTRIBUTING.md)

## License

Apache 2.0
