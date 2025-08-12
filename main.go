package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
)

var carrierText = `search_document: Acme Logistics is a trucking carrier based in Dallas, Texas, United States. 
They operate flatbed and dry van equipment and serve the Midwest and Southeast regions. 
Specializations include hazmat and oversize loads. 
Insurance status is active, with a safety rating of satisfactory. 
Status: active and preferred carrier. 
Additional notes: Known for timely deliveries and excellent customer service.`

var searchText = `search_query: flatbed carriers in Texas with hazmat certification`

type EmbedRequest struct {
	Text       string `json:"text"`
	PrimaryKey int64  `json:"primary_key"`
}

type SearchRequest struct {
	Query string `json:"query"`
	Limit int    `json:"limit"`
}

var cs *ClientService

func main() {
	var err error
	cs, err = NewClientService()
	if err != nil {
		log.Fatalf("Failed to init client service %v", err)
	}

	http.HandleFunc("/embed", embedHandler)
	http.HandleFunc("/search", searchHandler)

	fmt.Println("Server running on :8081")
	log.Fatal(http.ListenAndServe(":8081", nil))
}

func embedHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Only POST allowed", http.StatusMethodNotAllowed)
		return
	}

	var req EmbedRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	err := cs.StoreCarrierEmbedding("search_document"+req.Text, req.PrimaryKey)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to store embedding: %v", err), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(`{"status":"embedding stored"}`))
}

func searchHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Only GET allowed", http.StatusMethodNotAllowed)
		return
	}

	query := r.URL.Query().Get("query")
	limitStr := r.URL.Query().Get("limit")
	if query == "" {
		http.Error(w, "Missing query parameter", http.StatusBadRequest)
		return
	}

	limit := 10
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil {
			limit = l
		}
	}

	results, err := cs.RetrieveByQuery("search_query"+query, limit)
	if err != nil {
		http.Error(w, fmt.Sprintf("Search failed: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(results)
}
