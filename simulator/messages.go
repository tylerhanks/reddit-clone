package main

// Message types to encapsulate the different server requests we can make
// and responses we can receive

type RegisterAccountRequest struct {
	username string
	email    string
	password string
}

type RegisterAccountResponse struct {
	id int64
}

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
