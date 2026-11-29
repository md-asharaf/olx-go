package unit_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/md-asharaf/olx-go/internal/handlers"
)

func TestListProductsReturnsDummyListings(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/products", nil)
	response := httptest.NewRecorder()

	handlers.ListProducts(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, response.Code)
	}

	if contentType := response.Header().Get("Content-Type"); contentType != "application/json" {
		t.Fatalf("expected application/json, got %q", contentType)
	}

	var result struct {
		Data []struct {
			ID          string `json:"id"`
			Title       string `json:"title"`
			Description string `json:"description"`
			Price       int64  `json:"price"`
			City        string `json:"city"`
			Status      string `json:"status"`
		} `json:"data"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode products response: %v", err)
	}

	if len(result.Data) != 5 {
		t.Fatalf("expected 5 products, got %d", len(result.Data))
	}

	for _, product := range result.Data {
		if product.ID == "" || product.Title == "" || product.Description == "" || product.Price <= 0 || product.City == "" || product.Status != "active" {
			t.Fatalf("unexpected product data: %+v", product)
		}
	}
}
