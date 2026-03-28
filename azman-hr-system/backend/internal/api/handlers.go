package api

import (
    "net/http"
    "github.com/gorilla/mux"
    "your_project/internal/models"
    "your_project/internal/service"
)

// Handler struct to hold dependencies
type Handler struct {
    HRService service.HRService
}

// NewHandler creates a new Handler
func NewHandler(hrService service.HRService) *Handler {
    return &Handler{HRService: hrService}
}

// RegisterRoutes registers the API routes
func (h *Handler) RegisterRoutes(r *mux.Router) {
    r.HandleFunc("/api/candidates", h.GetCandidates).Methods(http.MethodGet)
    r.HandleFunc("/api/candidates", h.CreateCandidate).Methods(http.MethodPost)
    r.HandleFunc("/api/candidates/{id}", h.UpdateCandidate).Methods(http.MethodPut)
    r.HandleFunc("/api/candidates/{id}", h.DeleteCandidate).Methods(http.MethodDelete)
}

// GetCandidates retrieves the list of candidates
func (h *Handler) GetCandidates(w http.ResponseWriter, r *http.Request) {
    candidates, err := h.HRService.GetAllCandidates()
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    // Respond with the list of candidates
    // Implement JSON response logic here
}

// CreateCandidate adds a new candidate
func (h *Handler) CreateCandidate(w http.ResponseWriter, r *http.Request) {
    var candidate models.Candidate
    // Implement logic to decode request body into candidate
    // Implement logic to create candidate using HRService
}

// UpdateCandidate updates an existing candidate
func (h *Handler) UpdateCandidate(w http.ResponseWriter, r *http.Request) {
    id := mux.Vars(r)["id"]
    var candidate models.Candidate
    // Implement logic to decode request body into candidate
    // Implement logic to update candidate using HRService
}

// DeleteCandidate removes a candidate
func (h *Handler) DeleteCandidate(w http.ResponseWriter, r *http.Request) {
    id := mux.Vars(r)["id"]
    // Implement logic to delete candidate using HRService
}