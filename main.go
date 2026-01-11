package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Book struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Author    string    `json:"author"`
	Read      bool      `json:"read"`
	CreatedAt time.Time `json:"created_at"`
}

type App struct {
	mu     sync.RWMutex
	books  map[string][]Book
	nextID map[string]int
}

var app = &App{
	books:  make(map[string][]Book),
	nextID: make(map[string]int),
}

func (a *App) getUserBooks(apiKey string) []Book {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.books[apiKey]
}

func (a *App) addBook(apiKey, title, author string) Book {
	a.mu.Lock()
	defer a.mu.Unlock()

	id := a.nextID[apiKey]
	if id == 0 {
		id = 1
	}

	book := Book{
		ID:        id,
		Title:     title,
		Author:    author,
		Read:      false,
		CreatedAt: time.Now(),
	}

	a.books[apiKey] = append(a.books[apiKey], book)
	a.nextID[apiKey] = id + 1
	return book
}

func (a *App) toggleBook(apiKey string, id int) bool {
	a.mu.Lock()
	defer a.mu.Unlock()

	books := a.books[apiKey]
	for i := range books {
		if books[i].ID == id {
			books[i].Read = !books[i].Read
			a.books[apiKey] = books
			return true
		}
	}
	return false
}

func (a *App) deleteBook(apiKey string, id int) bool {
	a.mu.Lock()
	defer a.mu.Unlock()

	books := a.books[apiKey]
	for i := range books {
		if books[i].ID == id {
			a.books[apiKey] = append(books[:i], books[i+1:]...)
			return true
		}
	}
	return false
}

func createBook(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	apiKey := r.Header.Get("X-API-Key")
	if apiKey == "" {
		http.Error(w, "API key required", http.StatusUnauthorized)
		return
	}

	title := strings.TrimSpace(r.FormValue("title"))
	author := strings.TrimSpace(r.FormValue("author"))

	if title == "" || len(title) > 100 {
		http.Error(w, "Invalid title", http.StatusBadRequest)
		return
	}

	book := app.addBook(apiKey, title, author)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(book)
}

func listBooks(w http.ResponseWriter, r *http.Request) {
	apiKey := r.Header.Get("X-API-Key")
	if apiKey == "" {
		http.Error(w, "API key required", http.StatusUnauthorized)
		return
	}

	books := app.getUserBooks(apiKey)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(books)
}

func toggleBook(w http.ResponseWriter, r *http.Request) {
	apiKey := r.Header.Get("X-API-Key")
	if apiKey == "" {
		http.Error(w, "API key required", http.StatusUnauthorized)
		return
	}

	idStr := strings.TrimPrefix(r.URL.Path, "/books/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	if app.toggleBook(apiKey, id) {
		w.WriteHeader(http.StatusOK)
	} else {
		http.Error(w, "Book not found", http.StatusNotFound)
	}
}

func deleteBook(w http.ResponseWriter, r *http.Request) {
	apiKey := r.Header.Get("X-API-Key")
	if apiKey == "" {
		http.Error(w, "API key required", http.StatusUnauthorized)
		return
	}

	idStr := strings.TrimPrefix(r.URL.Path, "/books/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	if app.deleteBook(apiKey, id) {
		w.WriteHeader(http.StatusOK)
	} else {
		http.Error(w, "Book not found", http.StatusNotFound)
	}
}

func main() {
	http.HandleFunc("/books", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "POST":
			createBook(w, r)
		case "GET":
			listBooks(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("/books/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "PATCH":
			toggleBook(w, r)
		case "DELETE":
			deleteBook(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	fmt.Println("Book Library API на :8080")
	http.ListenAndServe(":8080", nil)
}
