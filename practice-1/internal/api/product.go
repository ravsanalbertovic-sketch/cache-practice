package handler

import (
	"encoding/json"
	"net/http"

	"ravsanalbertovic-sketch/cache-practice/practice-1/internal/entity"
	"ravsanalbertovic-sketch/cache-practice/practice-1/internal/usecase"
)

// DTO для работы с JSON
type productDTO struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

type Handler struct {
	Create Create
	Get    Get
	GetAll GetAll
	Update Update
	Delete Delete
}

func NewHandler(u *usecase.Usecase) Handler {
	return Handler{
		Create: Create{usecase: u},
		Get:    Get{usecase: u},
		GetAll: GetAll{usecase: u},
		Update: Update{usecase: u},
		Delete: Delete{usecase: u},
	}
}

// --- CREATE (POST /products) ---

type Create struct {
	usecase *usecase.Usecase
}

func (h Create) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Title string `json:"title"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.usecase.Create(r.Context(), req.Title); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

// --- GET BY ID (GET /products/{id}) ---

type Get struct {
	usecase *usecase.Usecase
}

func (h Get) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "id is required", http.StatusBadRequest)
		return
	}

	product, err := h.usecase.GetByID(r.Context(), id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	resp := productDTO{
		ID:    product.ID(),
		Title: product.Title(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// --- GET ALL (GET /products) ---

type GetAll struct {
	usecase *usecase.Usecase
}

func (h GetAll) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	products, err := h.usecase.GetAll(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	resp := make([]productDTO, 0, len(products))
	for _, p := range products {
		resp = append(resp, productDTO{
			ID:    p.ID(),
			Title: p.Title(),
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// --- UPDATE (PUT /products/{id}) ---

type Update struct {
	usecase *usecase.Usecase
}

func (h Update) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "id is required", http.StatusBadRequest)
		return
	}

	var req productDTO
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	product := entity.NewProduct(id, req.Title)
	if err := h.usecase.Update(r.Context(), *product); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

// --- DELETE (DELETE /products/{id}) ---

type Delete struct {
	usecase *usecase.Usecase
}

func (h Delete) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "id is required", http.StatusBadRequest)
		return
	}

	if err := h.usecase.Delete(r.Context(), id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
