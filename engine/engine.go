package engine

import (
	"database/sql"
	"hash/fnv"
	"log"
	"os"

	_ "github.com/mattn/go-sqlite3"
)

const dbfile string = "redditdata.db"
const createPath string = "create-tables.sql"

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
	insertString := `INSERT INTO users(username, email, password_hash)
	VALUES(?, ?, ?)`
	r.db.Exec(insertString, username, email, pw_hash)
}
