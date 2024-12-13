package engine

import (
	"database/sql"
	"fmt"
	"hash/fnv"
	"log"
	"os"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

const dbfile string = "../redditdata.db"
const createPath string = "../create-tables.sql"

/*--------------------------------------------*/
/*-- Data types for various parts of reddit --*/
/*--------------------------------------------*/

// Reddit users
type User struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	//Email        string    `json:"email"`
	CreationTime time.Time `json:"created_at"`
}

func (u User) String() string {
	return fmt.Sprintf("Username: %v\n\tID: %v\n\tJoined at: %v\n",
		u.Username, u.ID, u.CreationTime)
}

// Subreddits
type Subreddit struct {
	ID           int64     `json:"id"`
	Name         string    `json:"name"`
	Description  string    `json:"description"`
	CreationTime time.Time `json:"created_at"`
	OwnerID      int64     `json:"owner_id"`
}

func (s Subreddit) String() string {
	return fmt.Sprintf("%v\n\tID: %v\n\tDescription: %v\n\tCreated at: %v\n",
		s.Name, s.ID, s.Description, s.CreationTime)
}

// Threads encapsulate both posts and comments.
// A post is a thread with a title and a zero parentID while
// a comment is a thread without a title and with a non-zero parentID.
// This allows hierarchical comments.
type Thread struct {
	ID            int64     `json:"id"`
	AuthorID      int64     `json:"author_id"`
	AuthorName    string    `json:"author_name"`
	SubredditID   int64     `json:"subreddit_id"`
	SubredditName string    `json:"subreddit_name"`
	Title         string    `json:"title"`
	Content       string    `json:"content"`
	Upvotes       int64     `json:"upvotes"`
	CreationTime  time.Time `json:"created_at"`
	ParentID      int64     `json:"parent_id"`
	Level         int64     `json:"level"`
}

// Prints threads according to their level in the thread hierarchy.
func (t Thread) String() string {
	if t.Level == 0 { // Top level post
		return fmt.Sprintf("Title: %v\nContent: %v\nUpvotes: %v\n", t.Title, t.Content, t.Upvotes)
	}
	spaces := ""
	for i := int64(0); i < t.Level; i++ {
		spaces += "--"
	}
	return spaces + fmt.Sprintf("Upvotes: %v\t%v\t%v\n", t.Upvotes, t.Content, t.CreationTime)
}

// Private message between two users
type Message struct {
	ID           int64
	SenderName   string
	ReceiverName string
	Content      string
	SentAt       time.Time
}

func (m Message) String() string {
	return fmt.Sprintf("From %v, To %v: %v\t%v\n", m.SenderName, m.ReceiverName, m.Content, m.SentAt)
}

// Encapsulates the database for our website.
type RedditDB struct {
	db *sql.DB
}

// Initialize our database by calling the create-tables.sql script.
func (r *RedditDB) Initialize() {
	// Connect to the database
	var err error
	r.db, err = sql.Open("sqlite3", dbfile)
	if err != nil {
		log.Fatal(err)
	}
	// Create the tables
	c, err := os.ReadFile(createPath)
	if err != nil {
		log.Fatal(err)
	}
	createString := string(c)
	_, err = r.db.Exec(createString)
	if err != nil {
		log.Fatal(err)
	}
}

// A simple helper function to hash user passwords. We never want to store raw passwords.
func hash(s string) uint32 {
	h := fnv.New32a()
	h.Write([]byte(s))
	return h.Sum32()
}

/*---------------------*/
/*-- Account Queries --*/
/*---------------------*/

func (r *RedditDB) RegisterAccount(username string, password string) (int64, error) {
	pw_hash := hash(password)
	insertString := `INSERT INTO users(username, password_hash)
	VALUES(?, ?)`
	result, err := r.db.Exec(insertString, username, pw_hash)
	if err != nil {
		return 0, fmt.Errorf("RegisterAccount %v: %v", username, err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("RegisterAccount %v: %v", username, err)
	}
	return id, nil
}

func (r *RedditDB) UserByID(userID int64) (User, error) {
	queryString := `SELECT id, username, created_at FROM users WHERE id = ?`
	var user User

	row := r.db.QueryRow(queryString, userID)
	if err := row.Scan(&user.ID, &user.Username, &user.CreationTime); err != nil {
		return user, fmt.Errorf("UserById %v: %v", userID, err)
	}
	return user, nil
}

func (r *RedditDB) UserByName(username string) (User, error) {
	queryString := `SELECT id, username, created_at FROM users WHERE username = ?`
	var user User

	row := r.db.QueryRow(queryString, username)
	if err := row.Scan(&user.ID, &user.Username, &user.CreationTime); err != nil {
		return user, fmt.Errorf("UserByName %v: %v", username, err)
	}
	return user, nil
}

// Checks whether the supplied password matches the hashed password in the database
func (r *RedditDB) VerifyPassword(username string, password string) (bool, error) {
	queryString := `SELECT password_hash FROM users WHERE username = ?`

	var truePwHash uint32
	checkPwHash := hash(password)

	if err := r.db.QueryRow(queryString, username).Scan(&truePwHash); err != nil {
		return false, fmt.Errorf("VerifyPassword %v: %v", username, err)
	}

	return truePwHash == checkPwHash, nil
}

func (r *RedditDB) ComputeKarma(userID int64) (int64, error) {
	queryString := `SELECT COALESCE(SUM(upvotes),0) FROM threads WHERE author_id = ?`
	var karma int64
	//err := r.db.QueryRow(queryString, userID).Scan(&karma)
	row := r.db.QueryRow(queryString, userID)
	if err := row.Scan(&karma); err != nil {
		return 0, fmt.Errorf("ComputeKarma %v: %v", userID, err)
	}
	return karma, nil
}

/*-----------------------*/
/*-- Subreddit Queries --*/
/*-----------------------*/

// Create a new subreddit
func (r *RedditDB) CreateSubreddit(name string, description string, ownerID int64) (int64, error) {
	createString := `INSERT INTO subreddits(name, description, owner_id)
	VALUES(?, ?, ?)`
	result, err := r.db.Exec(createString, name, description, ownerID)
	if err != nil {
		return 0, fmt.Errorf("CreateSubreddit: %v", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("CreateSubreddit: %v", err)
	}
	return id, nil
}

// Subscribe a user to a subreddit
func (r *RedditDB) JoinSubreddit(userID int64, subredditID int64) error {
	subscribeString := `INSERT INTO subscriptions(user_id, subreddit_id)
	VALUES(?, ?)`
	_, err := r.db.Exec(subscribeString, userID, subredditID)
	if err != nil {
		return fmt.Errorf("JoinSubreddit: %v", err)
	}
	return nil
}

// Unsubscribe a user from a subreddit
func (r *RedditDB) LeaveSubreddit(userID int64, subredditID int64) error {
	leaveString := `DELETE FROM subscriptions
	WHERE user_id = ? AND subreddit_id = ?`
	_, err := r.db.Exec(leaveString, userID, subredditID)
	if err != nil {
		return fmt.Errorf("LeaveSubreddit: %v", err)
	}
	return nil
}

func (r *RedditDB) SubredditByID(subredditID int64) (Subreddit, error) {
	var subreddit Subreddit
	queryString := `SELECT * FROM subreddits WHERE id = ?`

	row := r.db.QueryRow(queryString, subredditID)
	if err := row.Scan(&subreddit.ID, &subreddit.Name, &subreddit.Description, &subreddit.CreationTime, &subreddit.OwnerID); err != nil {
		return subreddit, fmt.Errorf("SubredditByID %v: %v", subredditID, err)
	}
	return subreddit, nil
}

func (r *RedditDB) SubredditByName(subredditName string) (Subreddit, error) {
	var subreddit Subreddit
	queryString := `SELECT * FROM subreddits WHERE name = ?`

	row := r.db.QueryRow(queryString, subredditName)
	if err := row.Scan(&subreddit.ID, &subreddit.Name, &subreddit.Description, &subreddit.CreationTime, &subreddit.OwnerID); err != nil {
		return subreddit, fmt.Errorf("SubredditByName %v: %v", subredditName, err)
	}
	return subreddit, nil
}

func (r *RedditDB) SubredditsByRecency() ([]Subreddit, error) {
	var subs []Subreddit

	queryString := `SELECT id, name, description, created_at FROM subreddits ORDER BY created_at`

	rows, err := r.db.Query(queryString)
	if err != nil {
		return nil, fmt.Errorf("SubredditsByRecency: %v", err)
	}
	defer rows.Close()

	for rows.Next() {
		var sub Subreddit
		if err := rows.Scan(&sub.ID, &sub.Name, &sub.Description, &sub.CreationTime); err != nil {
			return nil, fmt.Errorf("SubredditsByRecency: %v", err)
		}
		subs = append(subs, sub)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("SubredditsByRecency: %v", err)
	}
	return subs, nil
}

/*--------------------------*/
/*-- Subscription Queries --*/
/*--------------------------*/

// Return true if a user is subscribed to a given subreddit
func (r *RedditDB) IsSubscribed(userID int64, subredditID int64) (bool, error) {
	queryString := `SELECT count(*) FROM subscriptions WHERE user_id = ? AND subreddit_id = ?`
	var count int64
	err := r.db.QueryRow(queryString, userID, subredditID).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("IsSubscribed %v %v: %v", userID, subredditID, err)
	}
	if count == 1 {
		return true, nil
	} else {
		return false, nil
	}
}

// Get all subscriptions for a single user
func (r *RedditDB) UserSubreddits(userID int64) ([]Subreddit, error) {
	var subs []Subreddit

	queryString := `
		SELECT
			sub.id AS subreddit_id,
			sub.name,
			sub.description,
			sub.created_at
		FROM subscriptions s
		JOIN subreddits sub ON s.subreddit_id = sub.id
		WHERE s.user_id = ?
		ORDER BY s.subscribed_at`
	rows, err := r.db.Query(queryString, userID)
	if err != nil {
		return nil, fmt.Errorf("UserSubreddits %v: %v", userID, err)
	}
	defer rows.Close()

	for rows.Next() {
		var sub Subreddit
		if err := rows.Scan(&sub.ID, &sub.Name, &sub.Description, &sub.CreationTime); err != nil {
			return nil, fmt.Errorf("UserSubreddits %v: %v", userID, err)
		}
		subs = append(subs, sub)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("UserSubreddits %v: %v", userID, err)
	}
	return subs, nil
}

// Get a list of members of a given subreddit
func (r *RedditDB) SubredditMembers(subredditID int64) ([]User, error) {
	var users []User

	queryString := `
		SELECT
			u.id AS user_id,
			u.username,
			u.created_at
		FROM subscriptions s
		JOIN users u ON s.user_id = u.id
		WHERE s.subreddit_id = ?
		ORDER BY s.subscribed_at`

	rows, err := r.db.Query(queryString, subredditID)
	if err != nil {
		return nil, fmt.Errorf("SubredditMembers %v: %v", subredditID, err)
	}
	defer rows.Close()

	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Username, &u.CreationTime); err != nil {
			return nil, fmt.Errorf("SubredditMembers %v: %v", subredditID, err)
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("SubredditMembers %v: %v", subredditID, err)
	}
	return users, nil
}

/*------------------*/
/*-- Post Queries --*/
/*------------------*/

func (r *RedditDB) MakePost(title string, content string, subredditID int64, authorID int64) (int64, error) {
	createString := `INSERT INTO threads(author_id, subreddit_id, title, content, upvotes)
	VALUES(?,?,?,?,?)`

	result, err := r.db.Exec(createString, authorID, subredditID, title, content, 0)
	if err != nil {
		return 0, fmt.Errorf("MakePost: %v", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("MakePost: %v", err)
	}
	return id, nil
}

// Up or downvote a given thread depending on whether up is true.
func (r *RedditDB) VoteThread(threadID int64, up bool) error {
	var increment int64
	if up {
		increment = 1
	} else {
		increment = -1
	}

	_, err := r.db.Exec(`UPDATE threads SET upvotes = upvotes + ? WHERE id = ?`, increment, threadID)
	if err != nil {
		return fmt.Errorf("VoteThread %v: %v", threadID, err)
	}
	return nil
}

func (r *RedditDB) ThreadByID(threadID int64) (Thread, error) {
	var t Thread

	queryString := `SELECT threads.*, users.username, subreddits.name FROM threads
		LEFT JOIN users ON threads.author_id = users.id
		LEFT JOIN subreddits ON threads.subreddit_id = subreddits.id
		WHERE threads.id=?`

	if err := r.db.QueryRow(queryString, &t.ID, &t.AuthorID, &t.SubredditID, &t.ParentID, &t.Title, &t.Content, &t.Upvotes, &t.CreationTime, &t.AuthorName, &t.SubredditName); err != nil {
		return t, fmt.Errorf("ThreadByID %v: %v", threadID, err)
	}
	return t, nil
}

// Get a list of posts for a specified subreddit.
// If orderBy = "top", order posts by upvotes.
// If orderBy = "recent", order posts by recency.
func (r *RedditDB) GetPosts(subredditID int64, orderBy string) ([]Thread, error) {
	var posts []Thread

	queryString := `
		SELECT threads.*, users.username, subreddits.name FROM threads 
		LEFT JOIN users ON threads.author_id = users.id 
		LEFT JOIN subreddits ON threads.subreddit_id = subreddits.id`

	if orderBy == "top" {
		queryString += " ORDER BY upvotes"
	} else if orderBy == "recent" {
		queryString += " ORDER BY created_at DESC"
	} else {
		return nil, fmt.Errorf("bad input to get posts")
	}

	rows, err := r.db.Query(queryString)
	if err != nil {
		return nil, fmt.Errorf("GetPosts %v %v: %v", orderBy, subredditID, err)
	}

	defer rows.Close()

	for rows.Next() {
		var p Thread
		if err := rows.Scan(&p.ID, &p.AuthorID, &p.SubredditID, &p.ParentID, &p.Title, &p.Content, &p.Upvotes, &p.CreationTime, &p.AuthorName, &p.SubredditName); err != nil {
			return nil, fmt.Errorf("GetPosts %v %v: %v", orderBy, subredditID, err)
		}
		posts = append(posts, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("GetPosts %v %v: %v", orderBy, subredditID, err)
	}
	return posts, nil
}

/*
// Get a list of posts for a specified subreddit sorted by most upvotes
func (r *RedditDB) GetTopPosts(subredditID int64) ([]Thread, error) {
	var posts []Thread

	queryString := `SELECT id, author_id, subreddit_id, title, content, upvotes, created_at FROM threads
		WHERE subreddit_id = ? AND parent_id = 0 ORDER BY upvotes DESC`

	rows, err := r.db.Query(queryString, subredditID)
	if err != nil {
		return nil, fmt.Errorf("GetTopPosts %v: %v", subredditID, err)
	}
	defer rows.Close()

	for rows.Next() {
		var p Thread
		if err := rows.Scan(&p.ID, &p.AuthorID, &p.SubredditID, &p.Title, &p.Content, &p.Upvotes, &p.CreationTime); err != nil {
			return nil, fmt.Errorf("GetTopPosts %v: %v", subredditID, err)
		}
		posts = append(posts, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("GetTopPosts %v: %v", subredditID, err)
	}
	return posts, nil
}

// Get a list of posts for a specified subreddit sorted by most recently posted
func (r *RedditDB) GetRecentPosts(subredditID int64) ([]Thread, error) {
	var posts []Thread

	queryString := `SELECT id, author_id, subreddit_id, title, content, upvotes, created_at FROM threads
		WHERE subreddit_id = ? AND parent_id = 0 ORDER BY created_at DESC`

	rows, err := r.db.Query(queryString, subredditID)
	if err != nil {
		return nil, fmt.Errorf("GetRecentPosts %v: %v", subredditID, err)
	}
	defer rows.Close()

	for rows.Next() {
		var p Thread
		if err := rows.Scan(&p.ID, &p.AuthorID, &p.SubredditID, &p.Title, &p.Content, &p.Upvotes, &p.CreationTime); err != nil {
			return nil, fmt.Errorf("GetRecentPosts %v: %v", subredditID, err)
		}
		posts = append(posts, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("GetRecentPosts %v: %v", subredditID, err)
	}
	return posts, nil
}*/

/*---------------------*/
/*-- Comment Queries --*/
/*---------------------*/

// Comment on a thread with a new thread. Returns id of the new thread
func (r *RedditDB) MakeComment(parentThread int64, content string, authorID int64) (int64, error) {
	// Get the subreddit that the parent thread belongs to
	var subredditID int64
	err := r.db.QueryRow("SELECT subreddit_id FROM threads WHERE id = ?", parentThread).Scan(&subredditID)
	if err != nil {
		return 0, fmt.Errorf("MakeComment on parent %v: %v", parentThread, err)
	}
	createString := `INSERT INTO threads(author_id, subreddit_id, parent_id, content, upvotes)
		VALUES(?,?,?,?,0)`

	result, err := r.db.Exec(createString, authorID, subredditID, parentThread, content)
	if err != nil {
		return 0, fmt.Errorf("MakeComment on parent %v: %v", parentThread, err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("MakeComment on parent %v: %v", parentThread, err)
	}
	return id, nil
}

// Get all the comments of a post in hierarchical order.
func (r *RedditDB) GetComments(postID int64) ([]Thread, error) {
	var threads []Thread
	// TODO: modify this query to fill out the other thread fields!
	queryString := `
		WITH RECURSIVE thread_hierarchy AS (
    		-- Base case: Select the thread we are starting from (e.g., thread with ID = 1)
    		SELECT id, title, content, parent_id, upvotes, created_at, 0 AS level
    		FROM threads
    		WHERE id = ?  -- Replace ? with the thread ID you're starting from

    		UNION ALL

    		-- Recursive case: Find all children of the threads we've already selected
    		SELECT t.id, t.title, t.content, t.parent_id, t.upvotes, t.created_at, th.level + 1 AS level
    		FROM threads t
    		JOIN thread_hierarchy th ON t.parent_id = th.id
    		ORDER BY level DESC, created_at
		)
		-- Select all results from the recursive CTE and order by the level to maintain hierarchy
		SELECT id, title, content, parent_id, upvotes, created_at, level
		FROM thread_hierarchy`

	rows, err := r.db.Query(queryString, postID)
	if err != nil {
		return nil, fmt.Errorf("GetComments %v: %v", postID, err)
	}
	defer rows.Close()

	for rows.Next() {
		var t Thread
		if err := rows.Scan(&t.ID, &t.Title, &t.Content, &t.ParentID, &t.Upvotes, &t.CreationTime, &t.Level); err != nil {
			return nil, fmt.Errorf("GetComments %v: %v", postID, err)
		}
		threads = append(threads, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("GetComments %v: %v", postID, err)
	}
	return threads, nil
}

/*-----------------------------*/
/*-- Private Message Queries --*/
/*-----------------------------*/

func (r *RedditDB) SendMessage(senderID int64, receiverID int64, content string) (int64, error) {
	createString := `INSERT INTO messages(sender_id, receiver_id, content)
		VALUES(?,?,?)`

	result, err := r.db.Exec(createString, senderID, receiverID, content)
	if err != nil {
		return 0, fmt.Errorf("SendMessage from %v to %v: %v", senderID, receiverID, err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("SendMessage from %v to %v: %v", senderID, receiverID, err)
	}
	return id, nil
}

// Get all the messages between two users, sorted by recency
func (r *RedditDB) GetMessages(user1 int64, user2 int64) ([]Message, error) {
	var messages []Message

	queryString := `
		SELECT
			m.id,
			u1.username AS sender,
			u2.username AS receiver,
			m.content,
			m.sent_at
		FROM messages m
		JOIN users u1 ON m.sender_id = u1.id
		JOIN users u2 ON m.receiver_id = u2.id
		WHERE (m.sender_id = ? AND m.receiver_id = ?)
		   OR (m.sender_id = ? AND m.receiver_id = ?)
		ORDER BY m.sent_at`

	rows, err := r.db.Query(queryString, user1, user2, user2, user1)
	if err != nil {
		return nil, fmt.Errorf("GetMessages between %v and %v: %v", user1, user2, err)
	}
	defer rows.Close()

	for rows.Next() {
		var m Message
		if err := rows.Scan(&m.ID, &m.SenderName, &m.ReceiverName, &m.Content, &m.SentAt); err != nil {
			return nil, fmt.Errorf("GetMessages between %v and %v: %v", user1, user2, err)
		}
		messages = append(messages, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("GetMessages between %v and %v: %v", user1, user2, err)
	}
	return messages, nil
}
