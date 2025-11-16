package handler

import (
    "encoding/json"
    "log"
    "net/http"
    "subscription-service/internal/model"
    "subscription-service/internal/repository"
)

type SubscriptionHandler struct {
    Repo *repository.SubscriptionRepo
}

func NewSubscriptionHandler(repo *repository.SubscriptionRepo) *SubscriptionHandler {
    return &SubscriptionHandler{Repo: repo}
}

func (h *SubscriptionHandler) CreateSubscription(w http.ResponseWriter, r *http.Request) {
    var s model.Subscription
    if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    if err := h.Repo.Create(s); err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    log.Printf("Created subscription: %+v\n", s)
    w.WriteHeader(http.StatusCreated)
}

func (h *SubscriptionHandler) ListSubscriptions(w http.ResponseWriter, r *http.Request) {
    subs, err := h.Repo.GetAll()
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    json.NewEncoder(w).Encode(subs)
}

func (h *SubscriptionHandler) TotalPrice(w http.ResponseWriter, r *http.Request) {
    userID := r.URL.Query().Get("user_id")
    service := r.URL.Query().Get("service_name")
    start := r.URL.Query().Get("start")
    end := r.URL.Query().Get("end")

    total, err := h.Repo.GetTotalPrice(userID, service, start, end)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    json.NewEncoder(w).Encode(map[string]int{"total": total})
}
