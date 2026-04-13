package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Report struct {
	Id         int
	Timestamp  string
	ReportType string `json:"report_type"`
	Reason     string `json:"reason"`
}

func main() {
	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "OK",
		})
	})

	r.POST("/api/report", func(c *gin.Context) {
		var newReport Report
		if err := c.BindJSON(&newReport); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusCreated, gin.H{"message": "Reporte creado correctamente " + newReport.Reason + " " + newReport.ReportType})
	})

	r.Run()
}
