package main

import (
    "encoding/json"
    "log"

    stan "github.com/nats-io/stan.go"
)

type Order struct {
    OrderUID string `json:"order_uid"`
}

func main() {
    sc, _ := stan.Connect("test-cluster", "publisher", stan.NatsURL("nats://localhost:4222"))
    defer sc.Close()

    o := Order{OrderUID: "b563feb7b2b84b6test"}
    data, _ := json.Marshal(o)

    err := sc.Publish("orders", data)
    if err != nil {
        log.Fatal(err)
    }
    log.Println("Published order")
}
