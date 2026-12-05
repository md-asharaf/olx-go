package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/md-asharaf/olx-go/internal/dto"
	"github.com/md-asharaf/olx-go/internal/httpx"
	"github.com/md-asharaf/olx-go/internal/middlewares"
)

type ProductHandler struct {
	db  *sql.DB
	log *slog.Logger
}

func NewProductHandler(db *sql.DB, log *slog.Logger) *ProductHandler {
	return &ProductHandler{
		db:  db,
		log: log,
	}
}

type product struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Price       int64     `json:"price"`
	City        string    `json:"city"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

func (h ProductHandler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	requestId := middlewares.RequestIdFromContext(ctx)
	rows, err := h.db.QueryContext(ctx, `
		SELECT id, title, description, price, city, status, created_at
		FROM products
		ORDER BY created_at DESC
		LIMIT 10
		OFFSET 0
	`)
	if err != nil {
		h.log.Error("db.QueryContext", "request_id", requestId, "error", err)
		httpx.Error(w, http.StatusInternalServerError, "Failed to query products.", httpx.CodeInternalServerError, "")
		return
	}
	defer rows.Close()

	products := []product{}
	for rows.Next() {
		var p product
		if err := rows.Scan(&p.ID, &p.Title, &p.Description, &p.Price, &p.City, &p.Status, &p.CreatedAt); err != nil {
			h.log.Error("rows.Scan", "request_id", requestId, "error", err)
			httpx.Error(w, http.StatusInternalServerError, "Failed to scan product rows.", httpx.CodeInternalServerError, "")
			return
		}
		products = append(products, p)
	}

	if err := rows.Err(); err != nil {
		h.log.Error("rows.Err", "request_id", requestId, "error", err)
		httpx.Error(w, http.StatusInternalServerError, "Failed to scan product rows.", httpx.CodeInternalServerError, "")
		return
	}

	h.log.Info("Products fetched", "request_id", requestId, "products_count", len(products))

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(products)
}

func (h ProductHandler) Delete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	requestId := middlewares.RequestIdFromContext(ctx)
	id := r.PathValue("id")

	_, err := h.db.ExecContext(ctx, `
		DELETE FROM products
		WHERE id=$1
	`, id)
	if err != nil {
		h.log.Error("db.ExecContext", "request_id", requestId, "error", err)
		httpx.Error(w, http.StatusInternalServerError, "Failed to delete product.", httpx.CodeInternalServerError, "")
		return
	}

	h.log.Info("Product deleted", "request_id", requestId, "product_id", id)

	w.WriteHeader(http.StatusNoContent)
}

func (h ProductHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	requestId := middlewares.RequestIdFromContext(ctx)

	var body dto.CreateProductRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		h.log.Error("json.NewDecoder", "request_id", requestId, "error", err)
		httpx.Error(w, http.StatusBadRequest, "Invalid body", httpx.CodeMalformedJson, "")
		return
	}

	if err := body.Validate(); err != nil {
		var verr *dto.ValidationError
		errors.As(err, &verr)
		h.log.Error("body.Validate", "request_id", requestId, "error", err)
		httpx.Error(w, http.StatusUnprocessableEntity, err.Error(), httpx.CodeValidationFailed, verr.Field)
		return
	}

	row := h.db.QueryRowContext(ctx, `
		INSERT INTO products (title, description, price, city, status)
		values ($1, $2, $3, $4, $5)
		RETURNING id, title, created_at
	`, body.Title, body.Description, body.Price, body.City, body.Status)

	var res dto.CreateProductResponse
	if err := row.Scan(&res.ID, &res.Title, &res.CreatedAt); err != nil {
		h.log.Error("row.Scan", "request_id", requestId, "error", err)
		httpx.Error(w, http.StatusInternalServerError, "Failed to create product.", httpx.CodeInternalServerError, "")
		return
	}

	h.log.Info("Product created", "request_id", requestId, "product_id", res.ID)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(res)
}
