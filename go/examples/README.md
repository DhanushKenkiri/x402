# x402 Go Examples

This directory contains comprehensive examples demonstrating how to use the x402 payments protocol with Go applications.

## Available Examples

### 1. **Gin Server** (`gin/`)
A resource server using the popular [Gin web framework](https://github.com/gin-gonic/gin) with x402 payment middleware.

**When to use:** If your application already uses Gin or you're building a new service and want a modern, high-performance framework.

**Features:**
- Simple middleware setup
- Multiple route protection
- Easy error handling

**Quick start:**
```bash
cd serverexamples/server
go run main.go
# Access: http://localhost:4021/joke
```

### 2. **Standard Library HTTP** (`http/`)
A resource server using Go's built-in `net/http` package with x402 payment middleware.

**When to use:** For minimal dependencies, standard library purists, or integration with legacy systems.

**Features:**
- No external framework dependencies
- Lightweight and performant
- Compatible with any net/http middleware
- Demonstrates HTTP handler wrapping pattern

**Quick start:**
```bash
cd http
go run main.go
# Access: http://localhost:4022/api/data
```

### 3. **x402 Client** (`client/`)
A Go client library that demonstrates how to make HTTP requests to x402-protected endpoints, handling payment requirements automatically.

**When to use:** When your application needs to consume x402-protected APIs or integrate with multiple payment-required services.

**Features:**
- Automatic 402 Payment Required handling
- Payment requirement extraction
- Example facilitator integration
- Error handling patterns
- Status propagation and logging

**Quick start:**
```bash
cd client
go run main.go
# Default connects to http://localhost:4022/api/data
```

### 4. **Mainnet Example** (`mainnet/`)
A production-ready example using Coinbase Facilitator for mainnet payments.

**When to use:** For production deployments or testing with real Coinbase infrastructure.

**Requirements:**
- CDP API credentials (get from [Coinbase Developer Platform](https://portal.cdp.coinbase.com/))
- Set environment variables: `CDP_API_KEY_ID`, `CDP_API_KEY_SECRET`, `ADDRESS`

**Quick start:**
```bash
cd mainnet
export CDP_API_KEY_ID="your_key_id"
export CDP_API_KEY_SECRET="your_key_secret"
export ADDRESS="0xyouraddress"
go run main.go
```

## Configuration

### Common Environment Variables

All examples support these environment variables for configuration:

| Variable | Example | Description |
|----------|---------|-------------|
| `X402_FACILITATOR_URL` | `http://localhost:3000` | Facilitator endpoint for payment verification |
| `X402_ACCOUNT` | `0x209...` | Wallet address to receive payments |
| `X402_TESTNET` | `true` | Use testnet (base-sepolia) instead of mainnet |
| `CDP_API_KEY_ID` | (CDP portal) | Coinbase API key ID for mainnet |
| `CDP_API_KEY_SECRET` | (CDP portal) | Coinbase API secret for mainnet |

### Default Facilitator URLs

- **Testnet:** `http://localhost:3000`
- **Mainnet:** Use Coinbase Facilitator (requires CDP credentials)

## Architecture Patterns

### Server Middleware Pattern

All server examples follow this pattern:

```go
// 1. Create facilitator config
facilitatorConfig := &types.FacilitatorConfig{
    URL: "http://localhost:3000",
}

// 2. Create middleware with payment requirements
middleware := x402middleware.PaymentMiddleware(
    big.NewFloat(0.001),        // Price in USD
    "0xYourAddress",             // Receiver address
    x402middleware.WithFacilitatorConfig(facilitatorConfig),
    x402middleware.WithDescription("Endpoint description"),
)

// 3. Apply to protected routes
app.GET("/protected", middleware(handler))
```

### Client Request Pattern

The client example demonstrates this flow:

```
1. Make initial request to endpoint
   └─ Receive 402 Payment Required response
       └─ Extract X-PAYMENT-REQUIREMENTS header
           └─ Decode and parse payment requirements
               └─ Create signed payment transaction
                   └─ Retry request with X-PAYMENT header
                       └─ Success: receive content
```

## Error Handling

### Common HTTP Status Codes

| Code | Meaning | Recovery |
|------|---------|----------|
| `402` | Payment Required | Create payment and retry |
| `400` | Bad Request | Fix invalid payment payload |
| `403` | Payment Invalid | Verify signature and format |
| `500` | Server Error | Retry after delay |

### Example Error Handling

```go
if resp.StatusCode == http.StatusPaymentRequired {
    // Extract payment requirements
    reqHeader := resp.Header.Get("X-PAYMENT-REQUIREMENTS")
    // Create and sign payment
    // Retry with payment header
} else if resp.StatusCode >= 400 {
    // Handle other errors
}
```

## Performance Considerations

### Best Practices

1. **Connection Pooling:** Use a single `http.Client` instance for multiple requests
2. **Timeout Configuration:** Set reasonable timeouts (30s recommended for payment flow)
3. **Facilitator Caching:** Cache facilitator responses when appropriate
4. **Payment Tracking:** Implement idempotency for safe retries

### Benchmarking

All examples can be benchmarked with standard Go tools:

```bash
go test -bench=. -benchmem
```

## Security Considerations

1. **Private Keys:** Never hardcode private keys - use environment variables or secure vaults
2. **Payment Signatures:** Always verify payment signatures server-side
3. **TLS/HTTPS:** Use HTTPS in production environments
4. **Rate Limiting:** Implement rate limiting to prevent abuse
5. **Amount Verification:** Always verify payment amounts match expectations

## Troubleshooting

### Server Won't Start

```bash
# Check port is available
lsof -i :4021  # macOS/Linux
netstat -ano | findstr LISTENING  # Windows
```

### Payment Not Processing

1. Verify facilitator is running: `curl http://localhost:3000/health`
2. Check payment requirements are valid: `X-PAYMENT-REQUIREMENTS` header format
3. Verify account address matches receiver address
4. Ensure sufficient balance for payment

### Client Connection Issues

```bash
# Test connectivity to facilitator
curl -v http://localhost:3000/health
# Test x402 endpoint
curl -v http://localhost:4021/joke
```

## Next Steps

- Review the [x402 Project Ideas](../../PROJECT-IDEAS.md) for inspiration
- Check [Contributing Guidelines](../../CONTRIBUTING.md) for code standards
- Read the [x402 Specification](../../specs/x402-specification.md) for protocol details

## Additional Resources

- [Main x402 README](../../README.md)
- [Go Package Documentation](../README.md)
- [x402 Specification](../../specs/x402-specification.md)
- [Coinbase Developer Platform](https://portal.cdp.coinbase.com/)

## Contributing

Found an issue or have an improvement? Please:

1. Check existing [issues](../../issues) first
2. Create a new issue with: title, description, steps to reproduce
3. Or submit a PR with: code changes, tests, documentation updates

## License

Apache 2.0 - See [LICENSE](../../LICENSE)
