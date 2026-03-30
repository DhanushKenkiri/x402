# x402 Go Client Example

This example demonstrates how to build a Go client that can consume x402-protected APIs and handle payment requirements automatically.

## Features

- ✅ Automatic 402 Payment Required handling
- ✅ Payment requirements parsing
- ✅ Facilitator integration
- ✅ Comprehensive error handling  
- ✅ Production-ready patterns
- ✅ Logging and monitoring support

## Getting Started

### Prerequisites

- Go 1.18+
- x402 resource server running (see [Server Example](../server/))
- x402 facilitator running (see main x402 docs)

### Run the Example

```bash
go run main.go
```

This will:
1. Make a GET request to a protected endpoint
2. Receive 402 Payment Required response
3. Parse payment requirements
4. Demonstrate payment creation flow
5. Show error handling patterns

### Output

```
=== Example 1: GET Request ===
2024/01/15 10:30:45 Making GET request to http://localhost:4022/api/data
2024/01/15 10:30:45 Received 402 Payment Required - payment needed
2024/01/15 10:30:45 Payment required: 1000 wei
2024/01/15 10:30:45 Note: In production, you would create and sign a payment here
...
```

## Understanding the Code

### 1. Create a Client

```go
client, err := NewX402Client("http://localhost:3000", "0x...")
if err != nil {
    log.Fatal(err)
}
```

The client:
- Manages HTTP connections
- Tracks facilitator interactions
- Handles payment verification
- Manages retries and errors

### 2. Make a Payment Request

```go
data, err := client.GetWithPayment("https://api.example.com/resource")
if err != nil {
    log.Printf("Request failed: %v", err)
}
fmt.Println(string(data))
```

The request flow:
1. Send initial request → Get 402 + payment requirements
2. Parse requirements → Create payment transaction
3. Retry with payment → Receive content
4. Track operation → Return response

### 3. Handle Payment Requirements

```go
if resp.StatusCode == http.StatusPaymentRequired {
    // Extract requirements
    reqHeader := resp.Header.Get("X-PAYMENT-REQUIREMENTS")
    
    // Decode from base64
    decodedReq, _ := base64.StdEncoding.DecodeString(reqHeader)
    
    // Parse JSON
    var requirements []types.PaymentRequirements
    json.Unmarshal(decodedReq, &requirements)
    
    // Access requirement details
    req := requirements[0]
    fmt.Printf("Pay: %s %s to %s\n", 
        req.MaxAmountRequired,
        req.Asset,
        req.PayTo,
    )
}
```

## API Reference

### X402Client Methods

#### GetWithPayment

```go
func (c *X402Client) GetWithPayment(url string) ([]byte, error)
```

Makes a GET request with automatic payment handling.

**Parameters:**
- `url` - The endpoint URL

**Returns:**
- Response body bytes
- Error if request failed

**Example:**
```go
data, err := client.GetWithPayment("https://api.example.com/data")
```

#### PostWithPayment

```go
func (c *X402Client) PostWithPayment(url string, body interface{}) ([]byte, error)
```

Makes a POST request with automatic payment handling.

**Parameters:**
- `url` - The endpoint URL
- `body` - Request body (will be marshaled to JSON)

**Returns:**
- Response body bytes  
- Error if request failed

**Example:**
```go
payload := map[string]string{"key": "value"}
data, err := client.PostWithPayment("https://api.example.com/submit", payload)
```

#### VerifyPayment

```go
func (c *X402Client) VerifyPayment(paymentPayload string) error
```

Verifies a payment with the facilitator.

**Parameters:**
- `paymentPayload` - The payment payload to verify

**Returns:**
- Error if verification failed

**Example:**
```go
err := client.VerifyPayment(encodedPayment)
```

### Configuration

#### Environment Variables

```bash
# Facilitator endpoint
X402_FACILITATOR_URL="http://localhost:3000"

# Your wallet address
X402_ACCOUNT="0x209693Bc6afc0C5328bA36FaF03C514EF312287C"

# Use testnet
X402_TESTNET="true"
```

#### Programmatic Configuration

```go
client, _ := NewX402Client(
    "http://localhost:3000",  // Facilitator URL
    "0x209693...",            // Account address
)
```

## Implementation Patterns

### 1. Interceptor Pattern

Use a wrapper around `http.Client` to automatically inject payment headers:

```go
// Create client with custom transport
client := &http.Client{
    Transport: &paymentTransport{
        Base: http.DefaultTransport,
    },
}
```

### 2. Retry with Exponential Backoff

```go
import "github.com/cenkalti/backoff/v4"

policy := backoff.NewExponentialBackOff()
err := backoff.Retry(func() error {
    return makeRequest()
}, policy)
```

### 3. Context for Cancellation

```go
ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()

req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)
resp, _ := client.Do(req)
```

### 4. Circuit Breaker Pattern

```go
// Fail fast if facilitator is down
if failureCount > maxFailures {
    return ErrFacilitatorUnavailable
}
```

## Error Handling

### Common Scenarios

**Payment Required (402)**
```go
if resp.StatusCode == http.StatusPaymentRequired {
    // Extract and process payment requirements
    parsePaymentRequirements(resp.Header)
}
```

**Payment Invalid (400)**
```go
if resp.StatusCode == http.StatusBadRequest {
    // Payment payload malformed
    log.Printf("Invalid payment: %s", resp.Body)
}
```

**Payment Denied (403)**
```go
if resp.StatusCode == http.StatusForbidden {
    // Payment verification failed
    log.Printf("Payment verification failed")
}
```

**Server Error (5xx)**
```go
if resp.StatusCode >= 500 {
    // Retry with backoff
    retryWithBackoff()
}
```

### Error Recovery

```go
func (c *X402Client) retryWithBackoff(fn func() error, maxRetries int) error {
    for i := 0; i < maxRetries; i++ {
        err := fn()
        if err == nil {
            return nil
        }
        wait := time.Duration(math.Pow(2, float64(i))) * time.Second
        time.Sleep(wait)
    }
    return fmt.Errorf("failed after %d retries", maxRetries)
}
```

## Advanced Usage

### Custom Payment Signing

Implement your crypto signing logic:

```go
func (c *X402Client) createSignedPayment(req PaymentRequirements) (string, error) {
    // 1. Create payment transaction
    tx := createPaymentTX(req)
    
    // 2. Sign with your wallet
    signature := signTransaction(tx)  // Use your crypto library
    
    // 3. Create payload
    payload := types.PaymentPayload{
        X402Version: 1,
        Scheme:      "exact",
        Payload: &types.ExactEvmPayload{
            Signature: signature,
            // ... additional fields
        },
    }
    
    // 4. Encode and return
    return encodePayment(payload)
}
```

### Connection Pooling

```go
func NewX402Client(facilitatorURL, account string) (*X402Client, error) {
    httpClient := &http.Client{
        Timeout: 30 * time.Second,
        Transport: &http.Transport{
            MaxIdleConns:        100,
            MaxIdleConnsPerHost: 10,
            IdleConnTimeout:     90 * time.Second,
        },
    }
    // ...
}
```

### Monitoring and Observability

```go
// Track payment operations
type PaymentMetrics struct {
    TotalRequests   int64
    ValidPayments   int64
    FailedPayments  int64
    AverageCost     float64
}

// Log payment details
log.Printf("Payment: %s %s → %s (%s)", 
    amount, asset, recipient, txHash)
```

## Testing

### Unit Testing

```go
func TestGetWithPayment(t *testing.T) {
    client, _ := NewX402Client("http://localhost:3000", "0x...")
    
    // Mock HTTP responses
    mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.WriteHeader(http.StatusPaymentRequired)
        w.Header().Set("X-PAYMENT-REQUIREMENTS", encodeRequirements())
    }))
    defer mockServer.Close()
    
    // Test
    _, err := client.GetWithPayment(mockServer.URL)
    if err == nil {
        t.Errorf("Expected payment error")
    }
}
```

## Troubleshooting

### Issue: Connection Refused

```
dial tcp 127.0.0.1:3000: connect: connection refused
```

**Solution:** Ensure facilitator is running and accessible at the configured URL.

### Issue: 502 Bad Gateway

```
502 Bad Gateway from facilitator
```

**Solution:** 
- Check facilitator health: `curl http://localhost:3000/health`
- Review facilitator logs
- Verify network connectivity

### Issue: Invalid Payment Payload

```
400 Bad Request: Invalid payment signature
```

**Solution:**
- Verify payment is correctly signed
- Check signature format matches specification
- Ensure correct network (testnet vs mainnet)

### Debug Logging

Enable detailed logging:

```go
import "log"

// In X402Client methods:
log.Printf("Request URL: %s", url)
log.Printf("Requirements: %+v", paymentReqs)
log.Printf("Payment response: %s", resp.Status)
```

## Performance Tips

1. **Reuse HTTP Client** - Create once, share across requests
2. **Connection Pooling** - Configure `Transport.MaxIdleConns`
3. **Timeout Configuration** - Balance between responsiveness and reliability
4. **Caching** - Cache payment requirements when possible
5. **Batch Operations** - Group multiple payments for efficiency

## Next Steps

- Review [x402 Specification](../../specs/x402-specification.md)
- Study [Server Example](../server/README.md) to understand server-side
- Explore [HTTP Middleware Example](../http/README.md)
- Check [Contributing Guidelines](../../CONTRIBUTING.md)

## Resources

- [Payment Types Reference](../../specs/x402-specification.md)
- [Go Package Documentation](../)
- [Coinbase Developer Platform](https://portal.cdp.coinbase.com/)
- [x402 Protocol](../../README.md)

## Questions?

- Check existing [issues](../../issues)
- Open a new [issue](../../issues/new)
- See [Troubleshooting Guide](../../docs/troubleshooting.md)

## License

Apache 2.0
