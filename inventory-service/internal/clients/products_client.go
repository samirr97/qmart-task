package clients

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"inventory-service/internal/models"
)

type ProductsClient struct {
	baseURL    string
	httpClient *http.Client
}

func NewProductsClient() *ProductsClient {
	baseURL := os.Getenv("PRODUCTS_SERVICE_URL")
	if baseURL == "" {
		baseURL = "http://localhost:8080"
	}

	// Get timeout from env or default to 5 seconds
	timeout := 5 * time.Second
	if timeoutStr := os.Getenv("REQUEST_TIMEOUT"); timeoutStr != "" {
		if parsedTimeout, err := time.ParseDuration(timeoutStr); err == nil {
			timeout = parsedTimeout
		}
	}

	return &ProductsClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

// GetProduct fetches a product from the Products Service
func (c *ProductsClient) GetProduct(ctx context.Context, productID string) (*models.Product, error) {
	url := fmt.Sprintf("%s/api/products/%s", c.baseURL, productID)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		// Check if it's a timeout error
		if ctx.Err() == context.DeadlineExceeded {
			return nil, &ServiceError{
				Code:    "TIMEOUT",
				Message: "request to products service timed out",
			}
		}
		// Connection error
		return nil, &ServiceError{
			Code:    "SERVICE_UNAVAILABLE",
			Message: "unable to verify product: products service unavailable",
		}
	}
	defer resp.Body.Close()

	// Handle different status codes
	switch resp.StatusCode {
	case http.StatusOK:
		var product models.Product
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("error reading response: %w", err)
		}

		if err := json.Unmarshal(body, &product); err != nil {
			return nil, fmt.Errorf("error decoding response: %w", err)
		}

		return &product, nil

	case http.StatusNotFound:
		return nil, &ServiceError{
			Code:    "PRODUCT_NOT_FOUND",
			Message: fmt.Sprintf("product %s not found", productID),
		}

	case http.StatusInternalServerError:
		return nil, &ServiceError{
			Code:    "PRODUCTS_SERVICE_ERROR",
			Message: "products service returned an error",
		}

	default:
		return nil, &ServiceError{
			Code:    "UNKNOWN_ERROR",
			Message: fmt.Sprintf("unexpected status code: %d", resp.StatusCode),
		}
	}
}

// GetHealthURL returns the health check URL for Products Service
func (c *ProductsClient) GetHealthURL() string {
	return fmt.Sprintf("%s/api/health", c.baseURL)
}

// ServiceError represents an error from the Products Service
type ServiceError struct {
	Code    string
	Message string
}

func (e *ServiceError) Error() string {
	return e.Message
}
