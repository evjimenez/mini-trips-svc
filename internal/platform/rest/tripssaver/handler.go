package tripssaver

import (
	"context"
	"encoding/json"
	"mini-trips-svc/internal/operation/tripssaver"
	"net/http"
)

type handler struct {
	tripOperation tripssaver.TripCreator
}

func NewHandler(tripOperation tripssaver.TripCreator) *handler {
	return &handler{tripOperation: tripOperation}
}

func (h *handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var req Request
	var resp Response

	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	id, err := h.tripOperation.Create(context.Background(), tripssaver.Request{
		Tittle:    req.Tittle,
		Country:   req.Country,
		StartDate: req.StartDate,
		EndDate:   req.EndDate,
		Price:     req.Price,
		Status:    req.Status,
	})
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	resp.ID = id
	w.WriteHeader(http.StatusCreated)
	err = json.NewEncoder(w).Encode(resp)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
}
