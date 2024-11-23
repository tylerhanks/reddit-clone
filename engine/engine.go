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

func (r *RedditDB) RegisterAccount(username string, email string, password string) {
	pw_hash := hash(password)
	fmt.Printf("Password hash: %v\n", pw_hash)
	insertString := `INSERT INTO users(username, email, password_hash, karma)
	VALUES(?, ?, ?, ?)`
	r.db.Exec(insertString, username, email, pw_hash, 0)
}

type User struct {
	ID           int32
	Username     string
	Email        string
	PwHash       int32
	CreationTime time.Time
	Karma        int32
}

func (r *RedditDB) PrintUsers() {
	rows, err := r.db.Query("SELECT * FROM users")
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()
	// Loop through rows, using Scan to assign column data to struct fields.
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Username, &u.Email, &u.PwHash, &u.CreationTime, &u.Karma); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("User %q", u.Username)
	}
	if err := rows.Err(); err != nil {
		log.Fatal(err)
	}
}
