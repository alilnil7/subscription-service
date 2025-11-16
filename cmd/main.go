package main

import (
    "database/sql"
    "fmt"
    "log"
    "net/http"
    "subscription-service/internal/config"
    "subscription-service/internal/handler"
    "subscription-service/internal/repository"

    _ "github.com/lib/pq"
)

func main() {
    cfg := config.LoadConfig()
    dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
        cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName,
    )
    db, err := sql.Open("postgres", dsn)
    if err != nil {
        log.Fatal(err)
    }

    repo := repository.NewSubscriptionRepo(db)
    h := handler.NewSubscriptionHandler(repo)

    http.HandleFunc("/subscriptions", func(w http.ResponseWriter, r *http.Request) {
        if r.Method == http.MethodPost {
            h.CreateSubscription(w, r)
        } else if r.Method == http.MethodGet {
            h.ListSubscriptions(w, r)
        } else {
            w.WriteHeader(http.StatusMethodNotAllowed)
        }
    })

    http.HandleFunc("/subscriptions/total", h.TotalPrice)

    log.Printf("Server running at :%s", cfg.ServerPort)
    log.Fatal(http.ListenAndServe(":"+cfg.ServerPort, nil))
}
