package controllers

import (
	"context"
	"myapp/config"
	"myapp/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

func CreateCategory(c *gin.Context) {
	var category models.Category

	if err := c.ShouldBindJSON(&category); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Cuerpo de la petición inválido"})
		return
	}

	// Paso 1: Obtener el usuario del contexto (puesto por el middleware)
	user, exists := c.Get("user")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Usuario no encontrado en el contexto"})
		return
	}
	userID := user.(models.User).ID

	// Paso 2: Usar el ID del usuario real en la consulta
	query := `
		INSERT INTO categories (user_id, name) 
		VALUES ($1, $2) 
		RETURNING id, user_id, created_at
	`
	err := config.DB.QueryRow(
		context.Background(), 
		query, 
		userID, 
		category.Name,
	).Scan(&category.ID, &category.UserID, &category.CreatedAt)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "No se pudo crear la categoría"})
		return
	}

	c.JSON(http.StatusCreated, category)
}