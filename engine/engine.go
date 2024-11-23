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

type User struct {
	ID           int64
	Username     string
	Email        string
	CreationTime time.Time
	Karma        int32
}

func (u User) String() string {
	return fmt.Sprintf("Username: %v\n\tID: %v\n\tEmail: %v\n\tKarma: %v\n\tJoined at: %v\n",
		u.Username, u.ID, u.Email, u.Karma, u.CreationTime)
}

type Subreddit struct {
	ID           int64
	Name         string
	Description  string
	CreationTime time.Time
}

func (s Subreddit) String() string {
	return fmt.Sprintf("%v\n\tID: %v\n\tDescription: %v\n\tCreated at: %v\n",
		s.Name, s.ID, s.Description, s.CreationTime)
}

type RedditDB struct {
	db *sql.DB
}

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

func hash(s string) uint32 {
	h := fnv.New32a()
	h.Write([]byte(s))
	return h.Sum32()
}

/*---------------------*/
/*-- Account Queries --*/
/*---------------------*/

func (r *RedditDB) RegisterAccount(username string, email string, password string) (int64, error) {
	pw_hash := hash(password)
	insertString := `INSERT INTO users(username, email, password_hash, karma)
	VALUES(?, ?, ?, ?)`
	result, err := r.db.Exec(insertString, username, email, pw_hash, 0)
	if err != nil {
		return 0, fmt.Errorf("RegisterAccount: %v", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("RegisterAccount: %v", err)
	}
	return id, nil
}

/*-----------------------*/
/*-- Subreddit Queries --*/
/*-----------------------*/

// Create a new subreddit
func (r *RedditDB) CreateSubreddit(name string, description string) (int64, error) {
	createString := `INSERT INTO subreddits(name, description)
	VALUES(?, ?)`
	result, err := r.db.Exec(createString, name, description)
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

/*--------------------------*/
/*-- Subscription Queries --*/
/*--------------------------*/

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
			u.email,
			u.created_at,
			u.karma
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
		if err := rows.Scan(&u.ID, &u.Username, &u.Email, &u.CreationTime, &u.Karma); err != nil {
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
	createString := `INSERT INTO posts(author_id, subreddit_id, title, content, upvotes)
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

// TODO: queries for returning posts sorted by newest, most upvoted, etc.
