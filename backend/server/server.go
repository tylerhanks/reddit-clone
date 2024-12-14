package main

import (
	"log"
	"net/http"
	"reddit-clone/engine"
	"strconv"

	"github.com/gin-gonic/gin"
)

// Server.go
// Most of these functions just wrap one of the engine database calls
// and expose them as API endpoints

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

// Successful login returns a JSON web token which allows the user to make
// subsequent credentialed calls to /protected API routes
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
	Name        string `json:"name" binding:"required"`
	Description string `json:"description" binding:"required"`
}

func createSubreddit(c *gin.Context) {
	userID, _ := c.Get("currentUserID")

	var createSubInput CreateSubInput

	if err := c.ShouldBindJSON(&createSubInput); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		log.Println(err)
		return
	}

	subID, err := rdb.CreateSubreddit(createSubInput.Name, createSubInput.Description, userID.(int64))

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		log.Println(err)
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

func getPosts(orderBy string) gin.HandlerFunc {
	return func(c *gin.Context) {
		subredditName := c.Param("subredditName")

		subreddit, err := rdb.SubredditByName(subredditName)
		if err != nil {
			log.Println(err)
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		posts, err := rdb.GetPosts(subreddit.ID, orderBy)
		if err != nil {
			log.Println(err)
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"subreddit": subreddit, "posts": posts})
	}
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

type CommentInput struct {
	Content string `json:"content" binding:"required"`
}

func newComment(c *gin.Context) {
	var commentInput CommentInput

	if err := c.ShouldBindJSON(&commentInput); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, _ := c.Get("currentUserID")
	parentID, err := strconv.Atoi(c.Param("parentID"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	commentID, err := rdb.MakeComment(int64(parentID), commentInput.Content, userID.(int64))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"comment_id": commentID})
}

func getThread(c *gin.Context) {
	threadID, err := strconv.Atoi(c.Param("threadID"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	thread, err := rdb.ThreadByID(int64(threadID))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"thread": thread})
}

func getThreads(c *gin.Context) {
	threadID, err := strconv.Atoi(c.Param("threadID"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	threads, err := rdb.GetComments(int64(threadID))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"threads": threads})
}

func getAllThreadsIDs(c *gin.Context) {
	threadIDs, err := rdb.AllThreadIDs()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, threadIDs)
}

func voteThread(up bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		threadID, err := strconv.Atoi(c.Param("threadID"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if err := rdb.VoteThread(int64(threadID), up); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.Status(http.StatusNoContent)
	}
}

type MessageInput struct {
	ReceiverID int64  `json:"receiver_id" binding:"required"`
	Content    string `json:"content" binding:"required"`
}

func sendMessage(c *gin.Context) {
	senderID, _ := c.Get("currentUserID")

	var messageInput MessageInput

	if err := c.ShouldBindJSON(&messageInput); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	messageID, err := rdb.SendMessage(senderID.(int64), messageInput.ReceiverID, messageInput.Content)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message_id": messageID})
}

func main() {
	rdb = &engine.RedditDB{}
	rdb.Initialize()

	// Seed the database with some initial data
	adminID, err := rdb.RegisterAccount("admin", "1234")
	if err != nil {
		log.Fatal(err)
	}
	sr1, err := rdb.CreateSubreddit("spicy memes", "The spiciest memes", adminID)
	if err != nil {
		log.Fatal(err)
	}
	p1, err := rdb.MakePost("Example Post Title", "Lorem Ipsum is simply dummy text of the printing and typesetting industry. Lorem Ipsum has been the industry's standard dummy text ever since the 1500s, when an unknown printer took a galley of type and scrambled it to make a type specimen book. It has survived not only five centuries, but also the leap into electronic typesetting, remaining essentially unchanged. It was popularised in the 1960s with the release of Letraset sheets containing Lorem Ipsum passages, and more recently with desktop publishing software like Aldus PageMaker including versions of Lorem Ipsum.", sr1, adminID)
	if err != nil {
		log.Fatal(err)
	}
	c1, err := rdb.MakeComment(p1, "A comment", adminID)
	if err != nil {
		log.Fatal(err)
	}
	_, err = rdb.MakeComment(c1, "Another comment", adminID)
	if err != nil {
		log.Fatal(err)
	}

	rdb.MakePost("Another One", "Huehuehuehue", sr1, adminID)

	rdb.CreateSubreddit("politics", "Flamewares incoming!", adminID)

	// Set up our API endpoint routes
	router := gin.Default()

	// User authentication
	router.POST("/register", registerUser)
	router.POST("/login", loginUser)

	// Public Subreddits API
	router.GET("/subreddits/recent", getSubreddits)
	router.GET("/subreddits/:subredditName", getSubreddit)
	router.GET("/subreddits/popularposts/:subredditName", getPosts("top"))
	router.GET("/subreddits/recentposts/:subredditName", getPosts("recent"))

	// Public Threads API
	router.GET("/threads/:threadID", getThread)
	router.GET("/comments/:threadID", getThreads)
	router.GET("/threadids", getAllThreadsIDs)

	// Protected routes require a server supplied JWT in every request header
	protected := router.Group("/protected")
	protected.Use(TokenAuthMiddleware())
	{
		// User API
		protected.GET("/me", getCurrentUser)
		protected.GET("/me/karma", getKarma)
		protected.GET("/me/issubscribed/:subredditID", isSubscribed)

		// Subreddit API
		protected.POST("/subreddits/create", createSubreddit)

		// Subscription API
		protected.POST("/subreddits/join/:subredditID", joinSubreddit)
		protected.POST("/subreddits/leave/:subredditID", leaveSubreddit)

		// Posts API
		protected.POST("/subreddits/post/:subredditID", newPost)

		// Comments API
		protected.POST("/subreddits/comment/:parentID", newComment)

		// Messaging API
		protected.POST("/messages/send", sendMessage)

		// Upvotes API
		protected.POST("/threads/upvote/:threadID", voteThread(true))
		protected.POST("/threads/downvote/:threadID", voteThread(false))

	}

	// Start the server
	log.Println("Starting server on port 8080")
	if err := router.Run("localhost:8080"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
