
package handlers

import (
    "transaction-service/src/middlewares"
    "encoding/json"
    "net/http"
    "transaction-service/src/models"
    "transaction-service/src/services"
    "database/sql"
    "github.com/prometheus/client_golang/prometheus"
    "github.com/prometheus/client_golang/prometheus/promhttp"
)

var requestCount = prometheus.NewCounter(prometheus.CounterOpts{
    Name: "transaction_requests_total",
    Help: "Total number of requests to transaction service",
})

func init() {
    prometheus.MustRegister(requestCount)
}

func SetupRoutes(db *sql.DB) http.Handler {
    mux := http.NewServeMux()
    mux.Handle("/metrics", promhttp.Handler())
    mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
        w.WriteHeader(http.StatusOK)
        w.Write([]byte("OK"))
    })

    mux.HandleFunc("/transactions", func(w http.ResponseWriter, r *http.Request) {
        requestCount.Inc()
        switch r.Method {
        case http.MethodGet:
            txs, err := services.GetAllTransactions(db)
            if err != nil {
                http.Error(w, "Failed to fetch transactions", http.StatusInternalServerError)
                return
            }
            json.NewEncoder(w).Encode(txs)
        case http.MethodPost:
            var tx models.Transaction
            json.NewDecoder(r.Body).Decode(&tx)
            err := services.CreateTransaction(db, tx)
            if err != nil {
                http.Error(w, "Failed to create transaction", http.StatusInternalServerError)
                return
            }
            w.WriteHeader(http.StatusCreated)
        }
    })
    return middlewares.AuthMiddleware(mux)
}
