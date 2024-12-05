package main

import (
	"log"
	"net/http"
	"reddit-clone/engine"

	"github.com/gin-gonic/gin"
)

var rdb *engine.RedditDB

type RegisterInput struct {
	Username string `json:"username" binding:"required"`
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type LoginInput struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func registerUser(c *gin.Context) {
	var registerInput RegisterInput

	if err := c.ShouldBindJSON(&registerInput); err != nil {
		log.Println("Error binding JSON.")
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	log.Println("Got to this point.")

	id, err := rdb.RegisterAccount(registerInput.Username, registerInput.Email, registerInput.Password)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "username or email already used"})
		return
	}

	user, err := rdb.UserByID(id)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": user})
}

func loginUser(c *gin.Context) {
	var loginInput LoginInput

	if err := c.ShouldBindJSON(&loginInput); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	pwMatched, err := rdb.VerifyPassword(loginInput.Username, loginInput.Password)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user not found"})
		return
	}

	if !pwMatched {
		c.JSON(http.StatusBadRequest, gin.H{"error": "incorrect password"})
		return
	}

	user, err := rdb.UserByName(loginInput.Username)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user"})
	}

	token, err := GenerateToken(user.ID)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"token": token})
}

func getCurrentUser(c *gin.Context) {
	userID, _ := c.Get("currentUserID")

	id := userID.(int64)

	user, err := rdb.UserByID(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user"})
	}

	c.JSON(http.StatusOK, user)
}

func main() {
	rdb = &engine.RedditDB{}
	rdb.Initialize()

	router := gin.Default()

	router.POST("/register", registerUser)
	router.POST("/login", loginUser)

	protected := router.Group("/protected")
	protected.Use(TokenAuthMiddleware())
	{
		protected.GET("/me", getCurrentUser)
	}

	// Start the server
	log.Println("Starting server on port 8080")
	if err := router.Run("localhost:8080"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
