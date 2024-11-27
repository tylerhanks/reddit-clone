package main

import "reddit-clone/engine"

// Message types to encapsulate the different server requests we can make
// and responses we can receive

type CreateSubredditRequest struct {
	name        string
	description string
}

type CreateSubredditResponse struct {
	id int64
}

type JoinRandomSubredditRequest struct {
	userID int64
}

type JoinSubredditRequest struct {
	userID      int64
	subredditID int64
}

type JoinSubredditResponse struct {
	subredditID int64
}

type LeaveSubredditRequest struct {
	userID      int64
	subredditID int64
}

type MakePostRequest struct {
	title       string
	content     string
	subredditID int64
	authorID    int64
}

type MakePostResponse struct {
	postID int64
}

type GetTopPostsRequest struct {
	subredditID int64
}

type GetTopPostsResponse struct {
	posts []engine.Thread
}

type VoteThreadRequest struct {
	threadID int64
	up       bool
}

type ComputeKarmaRequest struct {
	userID int64
}

type ComputeKarmaResponse struct {
	karma int64
}

type MakeCommentRequest struct {
	parentThread int64
	content      string
	authorID     int64
}

type GetCommentsRequest struct {
	postID int64
}

type GetCommentsResponse struct {
	comments []engine.Thread
}

type GetMessagesRequest struct {
	user1 int64
	user2 int64
}

type GetMessagesResponse struct {
	messages []engine.Message
}

type SendMessageRequest struct {
	senderID   int64
	receiverID int64
	content    string
}
