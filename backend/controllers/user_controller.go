package controllers

import (
	"context"
	"log" // Import the log package
	"myapp/config"
	"myapp/models"
	"net/http"
	"time"
	"os"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"github.com/golang-jwt/jwt/v5"
)

func RegisterUser(c *gin.Context) {
	var user models.User

	log.Println("1. Received new user registration request")

	if err := c.ShouldBindJSON(&user); err != nil {
		log.Printf("Error binding JSON: %v\n", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	log.Println("2. JSON body bound successfully")

	if user.Email == "" || user.Password == "" {
		log.Println("Validation failed: Email or password is empty")
		c.JSON(http.StatusBadRequest, gin.H{"error": "Email and password are required"})
		return
	}

	log.Println("3. Validation successful")

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("Error hashing password: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
		return
	}

	log.Println("4. Password hashed successfully")

	query := `INSERT INTO users (email, password_hash, created_at) VALUES ($1, $2, $3) RETURNING id`
	err = config.DB.QueryRow(context.Background(), query, user.Email, string(hashedPassword), time.Now()).Scan(&user.ID)

	if err != nil {
		log.Printf("Error inserting user into DB: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
		return
	}

	log.Printf("5. User inserted successfully with ID: %d\n", user.ID)

	user.Password = "" 

	c.JSON(http.StatusCreated, user)
}
func LoginUser(c *gin.Context) {
	var requestBody models.User
	var storedUser models.User

	// Leer el JSON de la petición
	if err := c.ShouldBindJSON(&requestBody); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	// Buscar al usuario en la BD
	query := `SELECT id, email, password_hash, created_at FROM users WHERE email = $1`
	err := config.DB.QueryRow(context.Background(), query, requestBody.Email).Scan(&storedUser.ID, &storedUser.Email, &storedUser.Password, &storedUser.CreatedAt)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}

	// Comparar contraseñas
	err = bcrypt.CompareHashAndPassword([]byte(storedUser.Password), []byte(requestBody.Password))
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}

	// --- Generación del Token JWT ---
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": storedUser.ID,
		"exp": time.Now().Add(time.Hour * 24 * 30).Unix(), // El token expira en 30 días
	})

	// Firmar el token con una clave secreta
	// TODO: Mover "SUPERSECRETKEY" a una variable de entorno
	tokenString, err := token.SignedString([]byte(os.Getenv("SECRET_KEY"))) 
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to create token"})
		return
	}

	// --- Éxito ---
	c.JSON(http.StatusOK, gin.H{"token": tokenString})
}