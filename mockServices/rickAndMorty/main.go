package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
)

func fetchAll(endpoint string) ([]map[string]interface{}, error) {
	results := []map[string]interface{}{}
	url := "https://rickandmortyapi.com/api/" + endpoint

	for {
		resp, err := http.Get(url)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()

		body, _ := io.ReadAll(resp.Body)
		var data map[string]interface{}
		if err := json.Unmarshal(body, &data); err != nil {
			return nil, err
		}

		items := data["results"].([]interface{})
		for _, item := range items {
			results = append(results, item.(map[string]interface{}))
		}

		info := data["info"].(map[string]interface{})
		next := info["next"]
		if next == nil || next == "" {
			break
		}
		url = next.(string)
	}
	return results, nil
}

func copyTracingHeaders(from, to *http.Request) {
	headers := []string{"traceparent", "tracestate", "x-request-id"}
	for _, h := range headers {
		if val := from.Header.Get(h); val != "" {
			to.Header.Set(h, val)
		}
	}
}

func charactersHandler(w http.ResponseWriter, r *http.Request) {
	data, err := fetchAll("character")
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	writeJSON(w, data)
}

func locationsHandler(w http.ResponseWriter, r *http.Request) {
	data, err := fetchAll("location")
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	writeJSON(w, data)
}

func episodesHandler(w http.ResponseWriter, r *http.Request) {
	data, err := fetchAll("episode")
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	writeJSON(w, data)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]string{
		"status": "ok",
	})
}

func forwardingToDummyJSON(w http.ResponseWriter, r *http.Request) {
	dummyJSONURL := os.Getenv("DUMMYJSON_URL")

	log.Printf("INCOMING HEADER: %s", r.Header.Get("traceparent"))

	outReq, err := http.NewRequestWithContext(r.Context(), "GET", dummyJSONURL+"/products", nil)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	copyTracingHeaders(r, outReq)

	log.Printf("OUTGOING HEADER: %s", outReq.Header.Get("traceparent"))

	resp, err := http.DefaultClient.Do(outReq)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer resp.Body.Close()

	for k, v := range resp.Header {
		w.Header()[k] = v
	}

	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body)
}

func writeJSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func main() {
	http.HandleFunc("/characters", charactersHandler)
	http.HandleFunc("/locations", locationsHandler)
	http.HandleFunc("/episodes", episodesHandler)
	http.HandleFunc("/test", forwardingToDummyJSON)
	http.HandleFunc("/health", healthHandler)

	fmt.Println("Server running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}