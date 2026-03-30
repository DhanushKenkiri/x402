# Go x402 Implementation

The Go implementation of the x402 payments protocol provides middleware and clients for building payment-protected services and consuming x402-enabled APIs.

## Table of Contents

- [Installation](#installation)
- [Quick Start](#quick-start)
- [Server-Side Usage](#server-side-usage)
  - [Gin Framework](#gin-framework)
  - [Standard Library (net/http)](#standard-library-nethttp)
  - [Configuration Options](#configuration-options)
- [Client-Side Usage](#client-side-usage)
- [Production Deployment](#production-deployment)
- [Examples](#examples)
- [Best Practices](#best-practices)
- [Troubleshooting](#troubleshooting)

## Installation

### Prerequisites

- Go 1.18 or later
- An x402 facilitator (local or remote)

### Install Package

```bash
go get github.com/coinbase/x402/go
```

### Verify Installation

```bash
go list github.com/coinbase/x402/go/pkg/...
```

## Quick Start

### Protected Endpoint in 3 Steps

1. **Import the package**
   ```go
   import x402gin "github.com/coinbase/x402/go/pkg/gin"
   ```

2. **Create middleware**
   ```go
   middleware := x402gin.PaymentMiddleware(
       big.NewFloat(0.001),                    // Price in USD
       "0x209693Bc6afc0C5328bA36FaF03C514EF312287C", // Receiver
       x402gin.WithFacilitatorConfig(facilConfig),
   )
   ```

3. **Protect routes**
   ```go
   router.GET("/premium", middleware(handlerFunc))
   ```

## Server-Side Usage

### Gin Framework

Perfect for modern, feature-rich applications:

```go
package main

import (
	"math/big"

	x402gin "github.com/coinbase/x402/go/pkg/gin"
	"github.com/coinbase/x402/go/pkg/types"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	facilitatorConfig := &types.FacilitatorConfig{
		URL: "http://localhost:3000",
	}

	// Protected endpoint
	r.GET(
		"/api/data",
		x402gin.PaymentMiddleware(
			big.NewFloat(0.001),
			"0x209693Bc6afc0C5328bA36FaF03C514EF312287C",
			x402gin.WithFacilitatorConfig(facilitatorConfig),
			x402gin.WithResource("http://localhost:4021/api/data"),
			x402gin.WithDescription("Access premium data"),
		),
		func(c *gin.Context) {
			c.JSON(200, gin.H{"data": "premium content"})
		},
	)

	// Free endpoint for comparison
	r.GET("/api/free", func(c *gin.Context) {
		c.JSON(200, gin.H{"data": "free content"})
	})

	r.Run(":4021")
}
```

**Run it:**
```bash
go run main.go
curl http://localhost:4021/api/free        # Works without payment
curl http://localhost:4021/api/data        # Returns 402 Payment Required
```

### Standard Library (net/http)

For minimal dependencies and maximum control:

```go
package main

import (
	"fmt"
	"math/big"
	"net/http"

	x402middleware "github.com/coinbase/x402/go/pkg/http"
	"github.com/coinbase/x402/go/pkg/types"
)

func main() {
	mux := http.NewServeMux()

	facilitatorConfig := &types.FacilitatorConfig{
		URL: "http://localhost:3000",
	}

	paymentMiddleware := x402middleware.PaymentMiddleware(
		big.NewFloat(0.001),
		"0x209693Bc6afc0C5328bA36FaF03C514EF312287C",
		x402middleware.WithFacilitatorConfig(facilitatorConfig),
	)

	// Protected route
	mux.HandleFunc("/api/data", paymentMiddleware(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprintf(w, `{"data": "premium"}`)
		}),
	))

	http.ListenAndServe(":4022", mux)
}
```

### Configuration Options

All middleware supports these options:

```go
x402gin.PaymentMiddleware(
	price,           // big.Float: Price in USD
	receiverAddress, // string: Wallet address to receive payments
	// Options:
	x402gin.WithFacilitatorConfig(config),      // Custom facilitator
	x402gin.WithResource(url),                  // Resource URL for payment metadata
	x402gin.WithDescription(desc),              // Human-readable description
	x402gin.WithAllowedMethods([]string{"GET"}), // Only allow specific HTTP methods
	x402gin.WithTestnet(true),                  // Use base-sepolia testnet
)
```

## Client-Side Usage

### Making Requests to x402-Protected Endpoints

```go
package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/coinbase/x402/go/pkg/types"
)

func fetchProtectedData(url string) error {
	// Step 1: Make initial request
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// Step 2: Check for payment requirement
	if resp.StatusCode == http.StatusPaymentRequired {
		// Get payment requirements
		reqHeader := resp.Header.Get("X-PAYMENT-REQUIREMENTS")
		decodedReq, _ := base64.StdEncoding.DecodeString(reqHeader)

		var paymentReqs []types.PaymentRequirements
		json.Unmarshal(decodedReq, &paymentReqs)

		fmt.Printf("Payment required: %s %s\n", 
			paymentReqs[0].MaxAmountRequired,
			paymentReqs[0].Asset,
		)

		// Step 3: Create signed payment (implement with your crypto library)
		// signedPayment := createAndSignPayment(paymentReqs[0])

		// Step 4: Retry with payment
		// req, _ := http.NewRequest("GET", url, nil)
		// req.Header.Set("X-PAYMENT", signedPayment)
		// resp, _ = http.DefaultClient.Do(req)
	}

	// Read successful response
	body, _ := io.ReadAll(resp.Body)
	fmt.Println(string(body))
	return nil
}
```

## Production Deployment

### Environment Variables

```bash
# Facilitator Configuration
export X402_FACILITATOR_URL="https://x402.coinbase.com"  # Public facilitator
export X402_RECEIVER_ADDRESS="0x..."                     # Wallet address

# For Coinbase Facilitator
export CDP_API_KEY_ID="your_key_id"
export CDP_API_KEY_SECRET="your_key_secret"

# Network Configuration
export X402_TESTNET="false"  # Use mainnet
export X402_NETWORK="base"   # base | base-sepolia
```

### Secure Configuration

```go
import (
	"os"
	"github.com/coinbase/x402/go/pkg/coinbasefacilitator"
)

func init() {
	keyID := os.Getenv("CDP_API_KEY_ID")
	keySecret := os.Getenv("CDP_API_KEY_SECRET")
	if keyID == "" || keySecret == "" {
		panic("CDP credentials not set")
	}
	facilitatorConfig := coinbasefacilitator.CreateFacilitatorConfig(keyID, keySecret)
	// Use facilitatorConfig...
}
```

## Examples

See the [examples](./examples) directory for:

- **[Gin Server](./examples/server)** - Protected endpoints with Gin
- **[HTTP Server](./examples/http)** - net/http middleware example  
- **[Client](./examples/client)** - Making requests to x402 endpoints
- **[Mainnet](./examples/mainnet)** - Production with Coinbase Facilitator

**Run examples:**
```bash
cd examples/server && go run main.go
cd examples/http && go run main.go
cd examples/client && go run main.go
cd examples/mainnet && go run main.go
```

## Best Practices

### 1. Error Handling

```go
if resp.StatusCode == http.StatusPaymentRequired {
	// Handle payment requirement
} else if resp.StatusCode == http.StatusBadRequest {
	// Invalid payment signature or format
} else if resp.StatusCode >= 500 {
	// Server error, implement retry logic
}
```

### 2. Amount Validation

```go
expectedAmount := big.NewFloat(0.001)
// Always verify amounts match before making payment
if paymentReq.MaxAmountRequired != expectedAmount.String() {
	return fmt.Errorf("unexpected payment amount")
}
```

### 3. Connection Pooling

```go
// Create client once, reuse for multiple requests
client := &http.Client{
	Timeout: 30 * time.Second,
	Transport: &http.Transport{
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 10,
	},
}
```

### 4. Idempotent Payments

```go
// Use correlation ID for safe retries
correlationID := "order-123-" + time.Now().Format(time.RFC3339)
req.Header.Set("X-Correlation-ID", correlationID)
```

## Troubleshooting

### Issue: 402 Response But No X-PAYMENT-REQUIREMENTS Header

**Cause:** Middleware not properly configured or facilitator not accessible

**Solution:**
```bash
# Check facilitator is running
curl -v http://localhost:3000/health

# Verify middleware configuration
# Ensure FacilitatorConfig.URL is correct
```

### Issue: Payment Verification Fails

**Cause:** Payment signature invalid or mismatched amounts

**Solution:**
```go
// Verify payment before signing:
if paymentReq.MaxAmountRequired != actualAmount {
    fmt.Println("Amount mismatch!")
    return fmt.Errorf("payment amount verification failed")
}

// Ensure correct network in payment
// base for mainnet, base-sepolia for testnet
```

### Issue: Connection Timeout

**Cause:** Facilitator endpoint unreachable or slow

**Solution:**
```go
// Increase timeout for payment flow
client.Timeout = 60 * time.Second

// Or implement exponential backoff:
import "github.com/cenkalti/backoff/v4"
```

### Debug Logging

Enable debug logs:
```go
import "log"

// In your handler:
log.Printf("Payment requirements: %+v", paymentReqs)
log.Printf("Payment validation response: %s", respData)
```

## API Reference

### Types

- `types.PaymentRequirements` - Payment metadata
- `types.PaymentPayload` - Client payment submission
- `types.VerifyResponse` - Facilitator verification result
- `types.SettleResponse` - Settlement confirmation
- `types.FacilitatorConfig` - Facilitator connection config

### Middleware Options

- `WithFacilitatorConfig()` - Set custom facilitator
- `WithResource()` - Set resource URL
- `WithDescription()` - Set human-readable description  
- `WithAllowedMethods()` - Restrict HTTP methods
- `WithTestnet()` - Use testnet (base-sepolia)

## Contributing

Found a bug or want to enhance? Please:

1. Check [Contributing Guidelines](../CONTRIBUTING.md)
2. Open an issue or submit a PR
3. Include tests and documentation

## Resources

- [x402 Protocol Specification](../specs/x402-specification.md)
- [Coinbase Developer Platform](https://portal.cdp.coinbase.com/)
- [Go Package Docs](https://pkg.go.dev/github.com/coinbase/x402/go)

## License

Apache 2.0 - See [LICENSE](../LICENSE)
