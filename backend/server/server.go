package main

import (
	"log"
	"net/http"
	"reddit-clone/engine"
	"strconv"

	"github.com/gin-gonic/gin"
)

var rdb *engine.RedditDB

type AuthInput struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func registerUser(c *gin.Context) {
	var authInput AuthInput

	if err := c.ShouldBindJSON(&authInput); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		log.Println("Error in ShouldBindJSON")
		log.Println(err)
		return
	}

	id, err := rdb.RegisterAccount(authInput.Username, authInput.Password)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "username already used"})
		log.Println("Error after RegisterAccount")
		log.Println(err)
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
	var authInput AuthInput

	if err := c.ShouldBindJSON(&authInput); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	pwMatched, err := rdb.VerifyPassword(authInput.Username, authInput.Password)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user not found"})
		return
	}

	if !pwMatched {
		c.JSON(http.StatusBadRequest, gin.H{"error": "incorrect password"})
		return
	}

	user, err := rdb.UserByName(authInput.Username)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user"})
		return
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
		log.Println(err)
		return
	}

	c.JSON(http.StatusOK, user)
}

func getKarma(c *gin.Context) {
	userID, _ := c.Get("currentUserID")

	id := userID.(int64)

	karma, err := rdb.ComputeKarma(id)

	if err != nil {
		c.JSON(http.StatusBadRequest, err.Error())
		return
	}

	c.JSON(http.StatusOK, gin.H{"karma": karma})
}

func isSubscribed(c *gin.Context) {
	userID, _ := c.Get("currentUserID")
	subredditID, err := strconv.Atoi(c.Param("subredditID"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, err := rdb.IsSubscribed(userID.(int64), int64(subredditID))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, res)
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
		return
	}

	c.JSON(http.StatusOK, subID)
}

func joinSubreddit(c *gin.Context) {
	userID, _ := c.Get("currentUserID")
	subredditID, err := strconv.Atoi(c.Param("subredditID"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := rdb.JoinSubreddit(userID.(int64), int64(subredditID)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

func leaveSubreddit(c *gin.Context) {
	userID, _ := c.Get("currentUserID")
	subredditID, err := strconv.Atoi(c.Param("subredditID"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := rdb.LeaveSubreddit(userID.(int64), int64(subredditID)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

func getSubreddits(c *gin.Context) {
	subs, err := rdb.SubredditsByRecency()

	if err != nil {
		log.Println(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, subs)
}

func getSubreddit(c *gin.Context) {
	subredditName := c.Param("subredditName")

	sub, err := rdb.SubredditByName(subredditName)

	if err != nil {
		log.Println(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, sub)
}

func getPopularPosts(c *gin.Context) {
	subredditName := c.Param("subredditName")

	subreddit, err := rdb.SubredditByName(subredditName)
	if err != nil {
		log.Println(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	posts, err := rdb.GetTopPosts(subreddit.ID)
	if err != nil {
		log.Println(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"subreddit": subreddit, "posts": posts})

}

type PostInput struct {
	Title   string `json:"title" binding:"required"`
	Content string `json:"content" binding:"required"`
}

func newPost(c *gin.Context) {
	var postInput PostInput

	if err := c.ShouldBindJSON(&postInput); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		log.Println(err)
		return
	}

	userID, _ := c.Get("currentUserID")
	subredditID, err := strconv.Atoi(c.Param("subredditID"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		log.Println(err)
		return
	}

	postID, err := rdb.MakePost(postInput.Title, postInput.Content, int64(subredditID), userID.(int64))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		log.Println(err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"post_id": postID})
}

func main() {
	rdb = &engine.RedditDB{}
	rdb.Initialize()

	adminID, err := rdb.RegisterAccount("admin", "1234")
	if err != nil {
		log.Fatal(err)
	}
	rdb.CreateSubreddit("spicy memes", "The spiciest memes", adminID)
	rdb.CreateSubreddit("politics", "Flamewares incoming!", adminID)

	router := gin.Default()
	//config := cors.DefaultConfig()
	//config.AllowOrigins = []string{"http://http://localhost:5173"}
	//router.Use(cors.New(config))

	router.POST("/register", registerUser)
	router.POST("/login", loginUser)

	router.GET("/subreddits/recent", getSubreddits)
	router.GET("/subreddits/:subredditName", getSubreddit)
	router.GET("/subreddits/popularposts/:subredditName", getPopularPosts)

	protected := router.Group("/protected")
	protected.Use(TokenAuthMiddleware())
	{
		// User API
		protected.GET("/me", getCurrentUser)
		protected.GET("/me/karma", getKarma)
		protected.GET("/me/issubscribed/:subredditID", isSubscribed)

		// Subreddit API
		// TODO: add api endpoint to get recent or popular subreddits
		protected.POST("/subreddits/create", createSubreddit)

		// Subscription API
		protected.POST("/subreddits/join/:subredditID", joinSubreddit)
		protected.POST("/subreddits/leave/:subredditID", leaveSubreddit)

		// Posts API
		protected.POST("/subreddits/post/:subredditID", newPost)

		// Comments API

		// Threads API

		// Messaging API

	}

	// Start the server
	log.Println("Starting server on port 8080")
	if err := router.Run("localhost:8080"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
