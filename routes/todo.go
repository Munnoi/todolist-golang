package routes

import (
    "todolist-golang/controllers"
    "github.com/gin-gonic/gin"
)

func TodoRoutes(r *gin.Engine) {
    todo := r.Group("/todos")
    {
        todo.GET("/", controllers.GetTodos)
        todo.POST("/", controllers.CreateTodo)
        todo.PUT("/:id", controllers.UpdateTodo)
        todo.DELETE("/:id", controllers.DeleteTodo)
    }
}
