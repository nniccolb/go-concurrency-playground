package main

import (
	"encoding/json"
	"log"
	"math/rand"
	"net/http"
	"sync"
	"time"
)

// Item represents a product in the order
type Item struct {
	Name     string  `json:"name"`
	Price    float64 `json:"price"`
	Discount float64 `json:"discount"` // percentage e.g., 10 = 10%
}

// Result represents calculated final price
type Result struct {
	Name       string  `json:"name"`
	FinalPrice float64 `json:"final_price"`
}

// calculatePrice simulates a CPU-intensive calculation
func calculatePrice(item Item) Result {
	// Simulate some processing (e.g., complex pricing rules)
	time.Sleep(time.Millisecond * time.Duration(rand.Intn(50))) // simulate delay
	final := item.Price * (1 - item.Discount/100)
	return Result{Name: item.Name, FinalPrice: final}
}

// handler processes multiple items concurrently
func handler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	}

	var items []Item
	if err := json.NewDecoder(r.Body).Decode(&items); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	results := make([]Result, len(items))
	var wg sync.WaitGroup
	for i, item := range items {
		wg.Add(1)
		go func(i int, item Item) {
			defer wg.Done()
			results[i] = calculatePrice(item)
		}(i, item)
	}
	log.Printf("s")
	wg.Wait()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(results)
}

func main() {
	rand.Seed(time.Now().UnixNano())
	http.HandleFunc("/calculate", handler)
	port := ":8080"
	log.Printf("Pricing microservice running on http://localhost%s", port)
	log.Fatal(http.ListenAndServe(port, nil))
}
