package engine

import (
	"fmt"
	"log"
)

func logErr(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func main() {
	// Get a greeting message and print it.
	var rdb RedditDB
	rdb.Initialize()
	adminID, err := rdb.RegisterAccount("admin", "admin@reddit-clone.com", "pw")
	logErr(err)

	memesID, err := rdb.CreateSubreddit("memes", "The best memes on the internet!", adminID)
	logErr(err)

	polID, err := rdb.CreateSubreddit("politics", "Flamewars incoming!", adminID)
	logErr(err)

	err = rdb.JoinSubreddit(adminID, memesID)
	logErr(err)

	err = rdb.JoinSubreddit(adminID, polID)
	logErr(err)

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

	p1, err := rdb.MakePost("Test Post 1", "Test Content 1", memesID, adminID)
	logErr(err)

	err = rdb.VoteThread(p1, true)
	logErr(err)

	err = rdb.VoteThread(p1, true)
	logErr(err)

	p2, err := rdb.MakePost("Test Post 2", "Test Content 2", memesID, adminID)
	logErr(err)

	err = rdb.VoteThread(p2, false)
	logErr(err)

	posts, err := rdb.GetTopPosts(memesID)
	logErr(err)
	for _, val := range posts {
		fmt.Print(val)
	}

	_, err = rdb.MakePost("Test Post 3", "Test Content 3", polID, adminID)
	logErr(err)

	_, err = rdb.MakePost("Test Post 4", "Test Content 4", polID, adminID)
	logErr(err)

	posts, err = rdb.GetRecentPosts(polID)
	logErr(err)
	for _, val := range posts {
		fmt.Print(val)
	}

	karma, err := rdb.ComputeKarma(adminID)
	logErr(err)
	fmt.Printf("Admin Karma: %v\n", karma)

	c1, err := rdb.MakeComment(p1, "Comment 1", adminID)
	logErr(err)
	_, err = rdb.MakeComment(c1, "Comment 2", adminID)
	logErr(err)
	_, err = rdb.MakeComment(p1, "Comment 3", adminID)
	logErr(err)

	threads, err := rdb.GetComments(p1)
	logErr(err)
	for _, val := range threads {
		fmt.Print(val)
	}

	user1, err := rdb.RegisterAccount("tyler", "teh.hanks@gmail.com", "12345")
	logErr(err)

	_, err = rdb.SendMessage(user1, adminID, "Hello!")
	logErr(err)
	_, err = rdb.SendMessage(adminID, user1, "Hi how are you?")
	logErr(err)
	_, err = rdb.SendMessage(user1, adminID, "I am well thanks for asking.")
	logErr(err)
	messages, err := rdb.GetMessages(user1, adminID)
	logErr(err)
	for _, val := range messages {
		fmt.Print(val)
	}
}
