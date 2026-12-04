package main

import (
	"net/http"
	"strconv"
	"sync"

	"github.com/gin-gonic/gin"
)

// ENTITY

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

// GENERIC STORE

type Store[T any] struct {
	Items  map[int]T
	NextID int
	Mu     sync.RWMutex
}

func newStore[T any]() *Store[T] {
	return &Store[T]{
		Items:  make(map[int]T),
		NextID: 1,
	}
}

// GENERIC CRUD

func crud[T any](
	r *gin.Engine,
	path string,
	s *Store[T],
	setID func(*T, int),
) {

	// GET ALL
	r.GET(path, func(c *gin.Context) {
		s.Mu.RLock()
		defer s.Mu.RUnlock()

		out := make([]T, 0, len(s.Items))

		for _, v := range s.Items {
			out = append(out, v)
		}

		c.JSON(http.StatusOK, out)
	})

	// GET BY ID
	r.GET(path+"/:id", func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))

		if err != nil || id < 1 {
			c.JSON(http.StatusBadRequest, gin.H{
				"message": "ID tidak valid",
			})
			return
		}

		s.Mu.RLock()
		v, ok := s.Items[id]
		s.Mu.RUnlock()

		if !ok {
			c.JSON(http.StatusNotFound, gin.H{
				"message": "Data tidak ditemukan",
			})
			return
		}

		c.JSON(http.StatusOK, v)
	})

	// CREATE
	r.POST(path, func(c *gin.Context) {
		var v T

		if err := c.ShouldBindJSON(&v); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"message": "JSON tidak valid",
			})
			return
		}

		s.Mu.Lock()

		id := s.NextID
		s.NextID++

		setID(&v, id)
		s.Items[id] = v

		s.Mu.Unlock()

		c.JSON(http.StatusCreated, v)
	})

	// UPDATE
	r.PUT(path+"/:id", func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))

		if err != nil || id < 1 {
			c.JSON(http.StatusBadRequest, gin.H{
				"message": "ID tidak valid",
			})
			return
		}

		var v T

		if err := c.ShouldBindJSON(&v); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"message": "JSON tidak valid",
			})
			return
		}

		s.Mu.Lock()
		defer s.Mu.Unlock()

		if _, ok := s.Items[id]; !ok {
			c.JSON(http.StatusNotFound, gin.H{
				"message": "Data tidak ditemukan",
			})
			return
		}

		setID(&v, id)
		s.Items[id] = v

		c.JSON(http.StatusOK, v)
	})

	// DELETE
	r.DELETE(path+"/:id", func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))

		if err != nil || id < 1 {
			c.JSON(http.StatusBadRequest, gin.H{
				"message": "ID tidak valid",
			})
			return
		}

		s.Mu.Lock()
		defer s.Mu.Unlock()

		if _, ok := s.Items[id]; !ok {
			c.JSON(http.StatusNotFound, gin.H{
				"message": "Data tidak ditemukan",
			})
			return
		}

		delete(s.Items, id)

		c.JSON(http.StatusOK, gin.H{
			"message": "Data berhasil dihapus",
		})
	})
}

// MAIN

func main() {
	r := gin.Default()

	// AUTHORS
	crud(r, "/authors", newStore[Author](),
		func(v *Author, id int) {
			v.ID = id
		})

	// BOOKS
	crud(r, "/books", newStore[Book](),
		func(v *Book, id int) {
			v.ID = id
		})

	// CATEGORIES
	crud(r, "/categories", newStore[Category](),
		func(v *Category, id int) {
			v.ID = id
		})

	// MEMBERS
	crud(r, "/members", newStore[Member](),
		func(v *Member, id int) {
			v.ID = id
		})

	// LOANS
	crud(r, "/loans", newStore[Loan](),
		func(v *Loan, id int) {
			v.ID = id
		})

	// RUN SERVER
	if err := r.Run(":8081"); err != nil {
		panic(err)
	}
}
