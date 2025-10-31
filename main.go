package main

import (
    "context"
    "database/sql"
    "encoding/json"
    "fmt"
    "log"
    "net/http"
    "sync"
    "syscall"
    _ "github.com/lib/pq"
    stan "github.com/nats-io/stan.go"
)

type Order struct {
    OrderUID string `json:"order_uid"`
}

var (
    cache = make(map[string]Order)
    mu    sync.RWMutex
)

func main() {
    db, err := sql.Open("postgres", getenv("DATABASE_URL", "postgres://user:password@localhost:5432/orders?sslmode=disable"))
    if err != nil { log.Fatal(err) }
    defer db.Close()

    // Восстановление кэша из БД
    rows, _ := db.Query("SELECT data FROM orders")
    for rows.Next() {
        var data []byte
        var o Order
        rows.Scan(&data)
        json.Unmarshal(data, &o)
        cache[o.OrderUID] = o
    }

    sc, err := stan.Connect("test-cluster", "client-1", stan.NatsURL(getenv("NATS_URL", "nats://localhost:4222")))
    if err != nil { log.Fatal(err) }

    sc.Subscribe("orders", func(m *stan.Msg) {
        var o Order
        if err := json.Unmarshal(m.Data, &o); err != nil {
            log.Println("Invalid JSON received", err)
            return
        }
        data, _ := json.Marshal(o)
        _, err = db.Exec(`INSERT INTO orders (order_uid, data) VALUES ($1, $2)
                          ON CONFLICT (order_uid) DO UPDATE SET data = $2`, o.OrderUID, data)
        if err != nil {
            log.Println("DB error", err)
            return
        }
        mu.Lock()
        cache[o.OrderUID] = o
        mu.Unlock()
    })

    http.HandleFunc("/order/", func(w http.ResponseWriter, r *http.Request) {
        id := r.URL.Path[len("/order/"):]
        mu.RLock()
        o, ok := cache[id]
        mu.RUnlock()
        if !ok {
            http.Error(w, "Order not found", 404)
            return
        }
        json.NewEncoder(w).Encode(o)
    })

    http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        http.ServeFile(w, r, "web/index.html")
    })

    fmt.Println("Server running on :8080")
    http.ListenAndServe(":8080", nil)
}

func getenv(key, fallback string) string {
    if v := getenvInternal(key); v != "" {
        return v
    }
    return fallback
}

func getenvInternal(k string) string {
    v, _ := syscall.Getenv(k)
    return v
}
