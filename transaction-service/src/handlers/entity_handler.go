
package handlers

import (
    "encoding/json"
    "net/http"
    "strconv"
    "transaction/src/models"
    "transaction/src/transactions"
    "database/sql"
    "github.com/prometheus/client_golang/prometheus"
    "github.com/prometheus/client_golang/prometheus/promhttp"
)

var requestCount = prometheus.NewCounter(prometheus.CounterOpts{
    Name: "transaction_requests_total",
    Help: "Total number of requests to transaction",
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

    mux.HandleFunc("/entities", func(w http.ResponseWriter, r *http.Request) {
        requestCount.Inc()
        switch r.Method {
        case http.MethodPost:
            var e models.Entity
            json.NewDecoder(r.Body).Decode(&e)
            err := transactions.CreateEntity(db, e)
            if err != nil {
                http.Error(w, "Create failed", http.StatusInternalServerError)
                return
            }
            w.WriteHeader(http.StatusCreated)
        case http.MethodGet:
            idStr := r.URL.Query().Get("id")
            id, _ := strconv.Atoi(idStr)
            e, err := transactions.GetEntity(db, id)
            if err != nil {
                http.Error(w, "Get failed", http.StatusInternalServerError)
                return
            }
            json.NewEncoder(w).Encode(e)
        case http.MethodPut:
            var e models.Entity
            json.NewDecoder(r.Body).Decode(&e)
            err := transactions.UpdateEntity(db, e)
            if err != nil {
                http.Error(w, "Update failed", http.StatusInternalServerError)
                return
            }
            w.WriteHeader(http.StatusOK)
        case http.MethodDelete:
            idStr := r.URL.Query().Get("id")
            id, _ := strconv.Atoi(idStr)
            err := transactions.DeleteEntity(db, id)
            if err != nil {
                http.Error(w, "Delete failed", http.StatusInternalServerError)
                return
            }
            w.WriteHeader(http.StatusOK)
        }
    })
    return mux
}
