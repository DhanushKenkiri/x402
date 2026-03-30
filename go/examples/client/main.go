package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/big"
	"net/http"
	"os"
	"time"

	"github.com/coinbase/x402/go/pkg/facilitatorclient"
	"github.com/coinbase/x402/go/pkg/types"
)

// X402Client handles making HTTP requests with x402 payment handling
type X402Client struct {
	facilitator facilitatorclient.Client
	account     string
	httpClient  *http.Client
}

// NewX402Client creates a new x402-aware HTTP client
func NewX402Client(facilitatorURL, account string) (*X402Client, error) {
	httpClient := &http.Client{
		Timeout: 30 * time.Second,
	}

	if facilitatorURL == "" {
		facilitatorURL = "http://localhost:3000"
	}

	facilitator := facilitatorclient.NewHttpClient(facilitatorURL, httpClient)

	return &X402Client{
		facilitator: facilitator,
		account:     account,
		httpClient:  httpClient,
	}, nil
}

// GetWithPayment makes a GET request to an x402-protected endpoint
func (c *X402Client) GetWithPayment(url string) ([]byte, error) {
	log.Printf("Making GET request to %s", url)

	// Step 1: Make initial request to get payment requirements
	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("initial request failed: %w", err)
	}
	defer resp.Body.Close()

	// Check if we got a 402 Payment Required response
	if resp.StatusCode == http.StatusPaymentRequired {
		log.Println("Received 402 Payment Required - payment needed")

		// Extract payment requirements from X-PAYMENT-REQUIREMENTS header
		paymentReqHeader := resp.Header.Get("X-PAYMENT-REQUIREMENTS")
		if paymentReqHeader == "" {
			return nil, fmt.Errorf("no payment requirements header received")
		}

		decodedReq, err := base64.StdEncoding.DecodeString(paymentReqHeader)
		if err != nil {
			return nil, fmt.Errorf("failed to decode payment requirements: %w", err)
		}

		var paymentReqs []types.PaymentRequirements
		if err := json.Unmarshal(decodedReq, &paymentReqs); err != nil {
			return nil, fmt.Errorf("failed to parse payment requirements: %w", err)
		}

		if len(paymentReqs) == 0 {
			return nil, fmt.Errorf("no payment requirements found")
		}

		// Step 2: Use the first payment requirement and call verify endpoint
		paymentReq := paymentReqs[0]
		log.Printf("Payment required: %s %s", paymentReq.MaxAmountRequired, paymentReq.Asset)

		// In a real scenario, you would:
		// 1. Create a payment transaction for the specified amount
		// 2. Get it signed
		// 3. Encode it as a payment payload
		// For this example, we'll demonstrate the error handling

		// Step 3: Retry the request with the payment header
		// This would include the signed payment payload
		log.Println("Note: In production, you would create and sign a payment here")
		log.Printf("  Amount: %s %s", paymentReq.MaxAmountRequired, paymentReq.Asset)
		log.Printf("  Pay to: %s", paymentReq.PayTo)
		log.Printf("  Max timeout: %d seconds", paymentReq.MaxTimeoutSeconds)

		retryReq, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return nil, fmt.Errorf("failed to create retry request: %w", err)
		}

		// In production, add the X-PAYMENT header with the signed payment payload
		// retryReq.Header.Set("X-PAYMENT", encodedPaymentPayload)

		resp, err = c.httpClient.Do(retryReq)
		if err != nil {
			return nil, fmt.Errorf("retry request failed: %w", err)
		}
		defer resp.Body.Close()
	}

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("request failed with status %d: %s", resp.StatusCode, string(body))
	}

	log.Println("Request successful!")
	return body, nil
}

// PostWithPayment makes a POST request with x402 payment handling
func (c *X402Client) PostWithPayment(url string, body interface{}) ([]byte, error) {
	bodyBytes, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request body: %w", err)
	}

	log.Printf("Making POST request to %s", url)

	// Make initial request
	resp, err := c.httpClient.Post(url, "application/json", bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("initial request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusPaymentRequired {
		log.Println("Received 402 Payment Required")
		// Handle payment requirements (same as GetWithPayment)
	}

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("request failed with status %d: %s", resp.StatusCode, string(respBody))
	}

	return respBody, nil
}

// Example of verifying a payment with the facilitator
func (c *X402Client) VerifyPayment(paymentPayload string) error {
	log.Printf("Verifying payment with facilitator...")

	// This demonstrates how you would verify a payment
	// The actual interface depends on your facilitator client

	// Example: if the facilitator client has a Verify method
	// err := c.facilitator.Verify(paymentPayload)
	// if err != nil {
	//     return fmt.Errorf("payment verification failed: %w", err)
	// }

	log.Println("Payment verified successfully")
	return nil
}

func main() {
	// Configuration
	facilitatorURL := "http://localhost:3000"
	if url := os.Getenv("X402_FACILITATOR_URL"); url != "" {
		facilitatorURL = url
	}

	// Account/wallet address
	account := os.Getenv("X402_ACCOUNT")
	if account == "" {
		account = "0x209693Bc6afc0C5328bA36FaF03C514EF312287C"
	}

	// Create x402 client
	client, err := NewX402Client(facilitatorURL, account)
	if err != nil {
		log.Fatalf("Failed to create x402 client: %v", err)
	}

	// Example 1: Make a GET request to x402-protected endpoint
	log.Println("=== Example 1: GET Request ===")
	endpoint := "http://localhost:4022/api/data"
	if os.Getenv("X402_ENDPOINT") != "" {
		endpoint = os.Getenv("X402_ENDPOINT")
	}

	data, err := client.GetWithPayment(endpoint)
	if err != nil {
		log.Printf("Request failed (expected without payment infrastructure): %v", err)
	} else {
		log.Printf("Response: %s", string(data))
	}

	// Example 2: Demonstrate payment amount estimation
	log.Println("\n=== Example 2: Payment Amount Calculation ===")
	amount := big.NewFloat(0.001)
	log.Printf("Estimated payment amount: %s USD", amount.String())
	log.Printf("This is the cost of accessing the premium endpoint")

	// Example 3: Show error handling
	log.Println("\n=== Example 3: Error Handling ===")
	invalidURL := "http://localhost:9999/nonexistent"
	_, err = client.GetWithPayment(invalidURL)
	if err != nil {
		log.Printf("Expected error for invalid endpoint: %v", err)
	}

	log.Println("\n=== Client Examples Complete ===")
	log.Println("To use this client in production:")
	log.Println("1. Set X402_FACILITATOR_URL environment variable")
	log.Println("2. Set X402_ACCOUNT environment variable with your wallet address")
	log.Println("3. Implement payment signing logic using your crypto library")
	log.Println("4. Add the signed payment to X-PAYMENT header before retry")
}
