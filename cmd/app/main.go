package main

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

func main() {
	var r = gin.Default()

	r.Any("/generate_204", func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})
	rReg := r.Group("/register")
	{

	}
	rLogin := r.Group("/login")
	{

	}
	rTodo := r.Group("/todo")
	{
		
	}


	r.Run(":8080")
}