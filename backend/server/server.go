package main

import (
	"log"
	"net/http"
	"reddit-clone/engine"
	"strconv"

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
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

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

func getKarma(c *gin.Context) {
	userID, _ := c.Get("currentUserID")

	id := userID.(int64)

	karma, err := rdb.ComputeKarma(id)

	if err != nil {
		c.JSON(http.StatusBadRequest, err.Error())
	}

	c.JSON(http.StatusOK, gin.H{"karma": karma})
}

type CreateSubInput struct {
	name        string
	description string
}

func createSubreddit(c *gin.Context) {
	userID, _ := c.Get("currentUserID")

	var createSubInput CreateSubInput

	if err := c.ShouldBindJSON(&createSubInput); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	subID, err := rdb.CreateSubreddit(createSubInput.name, createSubInput.description, userID.(int64))

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}

	c.JSON(http.StatusOK, subID)
}

func joinSubreddit(c *gin.Context) {
	userID, _ := c.Get("currentUserID")
	subredditID, err := strconv.Atoi(c.Param("subredditID"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}

	if err := rdb.JoinSubreddit(userID.(int64), int64(subredditID)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}
	c.Status(http.StatusNoContent)
}

func leaveSubreddit(c *gin.Context) {
	userID, _ := c.Get("currentUserID")
	subredditID, err := strconv.Atoi(c.Param("subredditID"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}

	if err := rdb.LeaveSubreddit(userID.(int64), int64(subredditID)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}
	c.Status(http.StatusNoContent)
}

func main() {
	rdb = &engine.RedditDB{}
	rdb.Initialize()

	adminID, err := rdb.RegisterAccount("admin", "admin@reddit-clone.com", "1234")
	if err != nil {
		log.Fatal(err)
	}
	rdb.CreateSubreddit("spicy memes", "The spiciest memes", adminID)
	rdb.CreateSubreddit("politics", "Flamewares incoming!", adminID)

	router := gin.Default()

	router.POST("/register", registerUser)
	router.POST("/login", loginUser)

	protected := router.Group("/protected")
	protected.Use(TokenAuthMiddleware())
	{
		// User API
		protected.GET("/me", getCurrentUser)
		protected.GET("/me/karma", getKarma)

		// Subreddit API
		// TODO: add api endpoint to get recent or popular subreddits
		protected.POST("/subreddits/create", createSubreddit)

		// Subscription API
		protected.POST("/subreddits/join/:subredditID", joinSubreddit)
		protected.POST("/subreddits/leave/:subredditID", leaveSubreddit)

	}

	// Start the server
	log.Println("Starting server on port 8080")
	if err := router.Run("localhost:8080"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
