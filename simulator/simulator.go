package main

import (
	"fmt"
	"log"
	"reddit-clone/engine"
)

func logErr(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func main() {
	// Get a greeting message and print it.
	var rdb engine.RedditDB
	rdb.Initialize()
	adminID, err := rdb.RegisterAccount("admin", "admin@reddit-clone.com", "pw")
	logErr(err)

	memesID, err := rdb.CreateSubreddit("memes", "The best memes on the internet!")
	logErr(err)

	polID, err := rdb.CreateSubreddit("politics", "Flamewars incoming!")
	logErr(err)

	err = rdb.JoinSubreddit(adminID, memesID)
	logErr(err)

	err = rdb.JoinSubreddit(adminID, polID)

	subs, err := rdb.UserSubreddits(adminID)
	logErr(err)

	for _, val := range subs {
		fmt.Print(val)
	}

	users, err := rdb.SubredditMembers(memesID)
	logErr(err)
	for _, val := range users {
		fmt.Print(val)
	}

	users, err = rdb.SubredditMembers(polID)
	logErr(err)
	for _, val := range users {
		fmt.Print(val)
	}

}
