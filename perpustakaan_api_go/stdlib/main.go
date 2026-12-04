package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

type Author struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Bio  string `json:"bio"`
}

type Book struct {
	ID         int    `json:"id"`
	Title      string `json:"title"`
	AuthorID   int    `json:"author_id"`
	CategoryID int    `json:"category_id"`
	Year       int    `json:"year"`
}

type Category struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type Member struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type Loan struct {
	ID         int    `json:"id"`
	BookID     int    `json:"book_id"`
	MemberID   int    `json:"member_id"`
	LoanDate   string `json:"loan_date"`
	ReturnDate string `json:"return_date"`
	Status     string `json:"status"`
}

type API struct {
	mu   sync.Mutex
	data map[string]map[int]any
	next map[string]int
}

func newAPI() *API {
	return &API{
		data: map[string]map[int]any{
			"authors":    {},
			"books":      {},
			"categories": {},
			"members":    {},
			"loans":      {},
		},

		next: map[string]int{
			"authors":    1,
			"books":      1,
			"categories": 1,
			"members":    1,
			"loans":      1,
		},
	}
}

func jsonResponse(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	_ = json.NewEncoder(w).Encode(value)
}

func validEntity(s string) bool {
	switch s {
	case "authors", "books", "categories", "members", "loans":
		return true
	}

	return false
}

func decode(r *http.Request, entity string) (any, error) {
	var v any

	switch entity {
	case "authors":
		v = &Author{}

	case "books":
		v = &Book{}

	case "categories":
		v = &Category{}

	case "members":
		v = &Member{}

	case "loans":
		v = &Loan{}
	}

	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		return nil, err
	}

	switch x := v.(type) {
	case *Author:
		return *x, nil

	case *Book:
		return *x, nil

	case *Category:
		return *x, nil

	case *Member:
		return *x, nil

	case *Loan:
		return *x, nil
	}

	return nil, http.ErrNotSupported
}

func assignID(v any, id int) any {
	switch x := v.(type) {
	case Author:
		x.ID = id
		return x

	case Book:
		x.ID = id
		return x

	case Category:
		x.ID = id
		return x

	case Member:
		x.ID = id
		return x

	case Loan:
		x.ID = id
		return x
	}

	return v
}

func (a *API) ServeHTTP(w http.ResponseWriter, r *http.Request) {

	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")

	if len(parts) < 1 || len(parts) > 2 || !validEntity(parts[0]) {
		jsonResponse(w, 404, map[string]string{
			"message": "Endpoint tidak ditemukan",
		})
		return
	}

	entity := parts[0]

	id, hasID := 0, len(parts) == 2

	if hasID {
		n, err := strconv.Atoi(parts[1])

		if err != nil || n < 1 {
			jsonResponse(w, 400, map[string]string{
				"message": "ID tidak valid",
			})
			return
		}

		id = n
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	switch r.Method {

	case http.MethodGet:

		if hasID {
			item, ok := a.data[entity][id]

			if !ok {
				jsonResponse(w, 404, map[string]string{
					"message": "Data tidak ditemukan",
				})
				return
			}

			jsonResponse(w, 200, item)
			return
		}

		list := make([]any, 0, len(a.data[entity]))

		for _, item := range a.data[entity] {
			list = append(list, item)
		}

		jsonResponse(w, 200, list)

	case http.MethodPost:

		if hasID {
			jsonResponse(w, 405, map[string]string{
				"message": "POST tidak memakai ID",
			})
			return
		}

		item, err := decode(r, entity)

		if err != nil {
			jsonResponse(w, 400, map[string]string{
				"message": "JSON tidak valid",
			})
			return
		}

		newID := a.next[entity]
		a.next[entity]++

		item = assignID(item, newID)

		a.data[entity][newID] = item

		jsonResponse(w, 201, item)

	case http.MethodPut:

		if !hasID {
			jsonResponse(w, 400, map[string]string{
				"message": "ID wajib disertakan",
			})
			return
		}

		if _, ok := a.data[entity][id]; !ok {
			jsonResponse(w, 404, map[string]string{
				"message": "Data tidak ditemukan",
			})
			return
		}

		item, err := decode(r, entity)

		if err != nil {
			jsonResponse(w, 400, map[string]string{
				"message": "JSON tidak valid",
			})
			return
		}

		item = assignID(item, id)

		a.data[entity][id] = item

		jsonResponse(w, 200, item)

	case http.MethodDelete:

		if !hasID {
			jsonResponse(w, 400, map[string]string{
				"message": "ID wajib disertakan",
			})
			return
		}

		if _, ok := a.data[entity][id]; !ok {
			jsonResponse(w, 404, map[string]string{
				"message": "Data tidak ditemukan",
			})
			return
		}

		delete(a.data[entity], id)

		jsonResponse(w, 200, map[string]string{
			"message": "Data berhasil dihapus",
		})

	default:

		w.Header().Set("Allow", "GET, POST, PUT, DELETE")

		jsonResponse(w, 405, map[string]string{
			"message": "Method tidak diizinkan",
		})
	}
}

func main() {

	api := newAPI()

	log.Println("================================")
	log.Println(" REST API PERPUSTAKAAN")
	log.Println(" Server berjalan di port 8081")
	log.Println("================================")

	log.Fatal(http.ListenAndServe(":8081", api))
}
