package main

import (
	"reddit-clone/engine"
)

func main() {
	// Get a greeting message and print it.
	var rdb engine.RedditDB
	rdb.Initialize()
	rdb.RegisterAccount("admin", "admin@reddit-clone.com", "pw")
	rdb.PrintUsers()
}
