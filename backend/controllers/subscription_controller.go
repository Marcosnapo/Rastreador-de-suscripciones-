package controllers

import (
	"context"
	"myapp/config"
	"myapp/models"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func CreateSubscription(c *gin.Context) {
	var subscription models.Subscription

	if err := c.ShouldBindJSON(&subscription); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Cuerpo de la petición inválido"})
		return
	}

	user, _ := c.Get("user")
	userID := user.(models.User).ID

	subscription.NextPaymentDate = time.Now().AddDate(0, 1, 0)
	subscription.StartDate = time.Now()

	query := `
		INSERT INTO subscriptions 
		(user_id, category_id, company_name, amount, billing_cycle, start_date, next_payment_date) 
		VALUES ($1, $2, $3, $4, $5, $6, $7) 
		RETURNING id, user_id, created_at
	`
	
	err := config.DB.QueryRow(
		context.Background(), 
		query, 
		userID, 
		subscription.CategoryID, 
		subscription.CompanyName, 
		subscription.Amount, 
		subscription.BillingCycle, 
		subscription.StartDate, 
		subscription.NextPaymentDate,
	).Scan(&subscription.ID, &subscription.UserID, &subscription.CreatedAt)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "No se pudo crear la suscripción"})
		return
	}

	c.JSON(http.StatusCreated, subscription)
}

func GetUserSubscriptions(c *gin.Context) {
	user, _ := c.Get("user")
	userID := user.(models.User).ID

	query := `SELECT id, user_id, category_id, company_name, amount, billing_cycle, start_date, next_payment_date, created_at FROM subscriptions WHERE user_id = $1`
	rows, err := config.DB.Query(context.Background(), query, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve subscriptions"})
		return
	}
	defer rows.Close()

	subscriptions := []models.Subscription{}
	for rows.Next() {
		var sub models.Subscription
		if err := rows.Scan(&sub.ID, &sub.UserID, &sub.CategoryID, &sub.CompanyName, &sub.Amount, &sub.BillingCycle, &sub.StartDate, &sub.NextPaymentDate, &sub.CreatedAt); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to scan subscription"})
			return
		}
		subscriptions = append(subscriptions, sub)
	}

	c.JSON(http.StatusOK, subscriptions)
}

func DeleteSubscription(c *gin.Context) {
	id := c.Param("id")

	user, _ := c.Get("user")
	userID := user.(models.User).ID

	query := `DELETE FROM subscriptions WHERE id = $1 AND user_id = $2`
	_, err := config.DB.Exec(context.Background(), query, id, userID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete subscription"})
		return
	}

	c.Status(http.StatusNoContent)
}