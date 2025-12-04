package main

import (
    "fmt"
    "math/rand"
    "net/http"
    "time"
)

func main() {
    http.HandleFunc("/webfortune", fortuneHandler)
    http.ListenAndServe(":8080", nil)
}

func fortuneHandler(w http.ResponseWriter, r *http.Request) {
    fortunes := []string{"大吉", "中吉", "吉", "末吉", "凶", "大凶"}
    rand.Seed(time.Now().UnixNano())
    result := fortunes[rand.Intn(len(fortunes))]
    fmt.Fprintf(w, "今の運勢は %s です！", result)
}
