package rest

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"inventory/internal/inventory"
)

type reserveReq struct {
	SKU        string `json:"SKU"`
	Qty        int    `json:"Qty"`
	TTLSeconds int    `json:"TTLSeconds"`
}

type reserveResp struct {
	ReservationID string `json:"reservationId"`
	Status        string `json:"status"`
	ExpiresAt     string `json:"expiresAt"`
}

type idReq struct {
	ReservationID string `json:"ReservationId"`
}

type statusResp struct {
	Status string `json:"status"`
}

func AttachRoutes(r chi.Router, store *inventory.Store) {
	r.Route("/v1", func(r chi.Router) {
		r.Post("/reservations", handleReserve(store))
		r.Post("/allocate", handleAllocate(store))
		r.Post("/release", handleRelease(store))
		r.Get("/stock/{sku}", handleGetStock(store))
	})
}

func handleReserve(store *inventory.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req reserveReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		res, err := store.Reserve(req.SKU, req.Qty, time.Duration(req.TTLSeconds)*time.Second)
		if err != nil {
			if err == inventory.ErrInsufficient {
				http.Error(w, "insufficient stock", http.StatusConflict)
				return
			}
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeJSON(w, http.StatusCreated, reserveResp{
			ReservationID: res.ID,
			Status:        string(res.Status),
			ExpiresAt:     res.ExpiresAt.Format(time.RFC3339),
		})
	}
}

func handleAllocate(store *inventory.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req idReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		res, err := store.Allocate(req.ReservationID)
		if err != nil {
			status := http.StatusBadRequest
			if err == inventory.ErrNotFound {
				status = http.StatusNotFound
			} else if err == inventory.ErrBadState {
				status = http.StatusConflict
			}
			http.Error(w, err.Error(), status)
			return
		}
		writeJSON(w, http.StatusOK, statusResp{Status: string(res.Status)})
	}
}

func handleRelease(store *inventory.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req idReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		res, err := store.Release(req.ReservationID)
		if err != nil {
			status := http.StatusBadRequest
			if err == inventory.ErrNotFound {
				status = http.StatusNotFound
			} else if err == inventory.ErrBadState {
				status = http.StatusConflict
			}
			http.Error(w, err.Error(), status)
			return
		}
		writeJSON(w, http.StatusOK, statusResp{Status: string(res.Status)})
	}
}

func handleGetStock(store *inventory.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sku := chi.URLParam(r, "sku")
		s := store.GetStock(sku)
		writeJSON(w, http.StatusOK, s)
	}
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
