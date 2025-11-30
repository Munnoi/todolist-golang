package controllers

import (
	"context"
	"net/http"
	"strconv"
	"todolist-golang/database"
	"todolist-golang/models"

	"github.com/gin-gonic/gin"
)


// GET /todos
func GetTodos(c *gin.Context) {
	rows, err := database.DB.Query(context.Background(), "SELECT id, title, completed FROM todos")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var todos []models.Todo
	for rows.Next() {
		var t models.Todo
		if err := rows.Scan(&t.ID, &t.Title, &t.Completed); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		todos = append(todos, t)
	}

	c.JSON(http.StatusOK, todos)
}


// POST /todos
func CreateTodo(c *gin.Context) {
	var todo models.Todo

	if err := c.BindJSON(&todo); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON"})
		return
	}

	err := database.DB.QueryRow(
		context.Background(),
		"INSERT INTO todos (title, completed) VALUES ($1, $2) RETURNING id",
		todo.Title,
		todo.Completed,
	).Scan(&todo.ID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, todo)
}


// PUT /todos/:id
func UpdateTodo(c *gin.Context) {
	id := c.Param("id")

	var todo models.Todo
	if err := c.BindJSON(&todo); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON"})
		return
	}

	_, err := database.DB.Exec(
		context.Background(),
		"UPDATE todos SET title=$1, completed=$2 WHERE id=$3",
		todo.Title,
		todo.Completed,
		id,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	todo.ID, _ = strconv.Atoi(id)
	c.JSON(http.StatusOK, todo)
}


// DELETE /todos/:id
func DeleteTodo(c *gin.Context) {
	id := c.Param("id")

	_, err := database.DB.Exec(
		context.Background(),
		"DELETE FROM todos WHERE id=$1",
		id,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Todo deleted"})
}
