package main

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Book struct {
	ID     int     `json:"id"`
	Title  string  `json:"title"`
	Author string  `json:"author"`
	Price  float64 `json:"price"`
}

var books = []Book{
	{ID: 1, Title: "Belajar Golang dari Nol", Author: "John Doe", Price: 150000},
	{ID: 2, Title: "Desain Sistem Backend", Author: "Jane Doe", Price: 200000},
}

func main() {
	router := gin.Default()

	router.GET("/books", func(c *gin.Context) {
		c.JSON(http.StatusOK, books)
	})

	router.GET("/books/:id", func(c *gin.Context) {
		idParam := c.Param("id")

		id, err := strconv.Atoi(idParam)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "ID harus berupa angka"})
			return
		}

		for _, book := range books {
			if book.ID == id {
				c.JSON(http.StatusOK, book)
				return
			}
		}

		c.JSON(http.StatusNotFound, gin.H{"message": "Buku tidak ditemukan"})
	})

	router.POST("/books", func(c *gin.Context) {
		var newBook Book

		if err := c.ShouldBindJSON(&newBook); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		newBook.ID = len(books) + 1
		books = append(books, newBook)

		c.JSON(http.StatusCreated, newBook)
	})

	router.Run(":3000")
}
