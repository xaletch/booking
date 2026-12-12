package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type booking struct {
	ID				string		`json:"id"`
	Price			float64		`json:"price"`
	StartTime	string		`json:"start_time"`
	EndTime		string		`json:"end_time"`
	Service		string		`json:"service"`
	Employee	string		`json:"employee"`
	Customer	string		`json:"customer"`
}

var bookings = []booking{
	{ ID: "1", Price: 100.00, StartTime: "10:00", EndTime: "12:00", Service: "Услуга 1", Employee: "Анатолий Викторович", Customer: "Дмитрий Д." },
	{ ID: "2", Price: 250.00, StartTime: "14:00", EndTime: "15:00", Service: "Услуга 2", Employee: "Анатолий Викторович", Customer: "Кирилл К." },
	{ ID: "3", Price: 399.00, StartTime: "15:30", EndTime: "16:30", Service: "Услуга 3", Employee: "Анатолий Викторович", Customer: "Владимир Н." },
}

func main() {
	router := gin.Default()
	
	router.GET("/bookings", getBookings)
	router.GET("/bookings/:id", getBookingById)
	router.POST("/bookings", createBookings)

	router.Run("localhost:8080")
}

func getBookings(c *gin.Context) {
	c.IndentedJSON(http.StatusOK, bookings)
}

func createBookings(c *gin.Context) {
	var newBooking booking

	if err := c.BindJSON(&newBooking); err != nil {
		return
	}

	bookings = append(bookings, newBooking)
	c.IndentedJSON(http.StatusCreated, newBooking)
}

func getBookingById(c *gin.Context) {
	id := c.Param("id")

	for _, a := range bookings {
		if a.ID == id {
			c.IndentedJSON(http.StatusOK, a)
			return
		}
	}
	c.IndentedJSON(http.StatusNotFound, gin.H{ "message": "booking not found" })
}
