package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
)

const base62Char = "0123456789abcdefghijklmnopqrstuvxywzABCDEFGHIJKLMNOPQRSTUVWXYZ"

func encodeBase62(id int64) string {
	if id == 0 {
		return string(base62Char[0])
	}
	slice := []byte{}
	for id > 0 {
		rem := id % 62
		slice = append(slice, base62Char[rem])
		id = id / 62

	}

	for i, j := 0, len(slice)-1; i < j; i, j = i+1, j-1 {
		slice[i], slice[j] = slice[j], slice[i]

	}
	return string(slice)
}

func main() {
	db_url := os.Getenv("DATABASE_URL")
	store, err := newStoring(db_url)

	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()

	http.HandleFunc("POST /shorten", func(w http.ResponseWriter, r *http.Request) {
		type long_URL struct {
			LongURL string `json:"long_url"`
		}

		type short_code struct {
			ShortCode string `json:"short_code"`
		}

		var input long_URL
		err := json.NewDecoder(r.Body).Decode(&input)
		if err != nil {
			http.Error(w, "Error in decode long_URL", http.StatusBadRequest)
			return
		}

		rawURL := strings.TrimSpace(input.LongURL)
		if rawURL == "" {
			http.Error(w, "Error in raw URL", http.StatusBadRequest)
			return
		}

		u, err := url.ParseRequestURI(rawURL)
		if err != nil || u.Scheme != "http" && u.Scheme != "https" || u.Host == "" {
			http.Error(w, "Error in Parse URL", http.StatusBadRequest)
			return
		}
		//err
		code, err := store.Save(rawURL)
		if err != nil {
			log.Fatal(err)
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)

		resp := short_code{
			ShortCode: code,
		}

		json.NewEncoder(w).Encode(resp)

	})

	http.HandleFunc("GET /{code}", func(w http.ResponseWriter, r *http.Request) {
		code := r.PathValue("code")
		if code == "" {
			http.Error(w, "Error path :", http.StatusBadRequest)
			return
		}
		//err
		longURL, b, err := store.Get(code)

		if err != nil {
			log.Fatal(err)
		}

		if !b {
			http.NotFound(w, r)
			return
		}

		http.Redirect(w, r, longURL, http.StatusFound)

	})
	fmt.Println("Listen 8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
