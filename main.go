package main

import (
    "todolist-golang/database"
    "todolist-golang/routes"
    "github.com/gin-gonic/gin"
)

func main() {
    r := gin.Default()

		// Serve frontend
    r.Static("/public", "./public")
		// Load index.html
    r.LoadHTMLFiles("public/index.html")

    // Route for homepage
    r.GET("/", func(c *gin.Context) {
        c.HTML(200, "index.html", nil)
    })

    database.ConnectDB()

    routes.TodoRoutes(r)

    r.Run(":8080")
}
