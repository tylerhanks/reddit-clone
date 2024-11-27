package main

import (
	"log"
	"strconv"
	"sync/atomic"
	"time"

	"reddit-clone/engine"

	"math/rand"

	"github.com/asynkron/protoactor-go/actor"
	"github.com/go-loremipsum/loremipsum"
)

var newRedditID atomic.Uint64
var loremIpsumGenerator = loremipsum.New()

const a = 1.1
const b = 2.7

func newSubredditName() string {
	newRedditID.Add(1)
	res := "r/subreddit" + strconv.Itoa(int(newRedditID.Load()))
	return res
}

func randomSubredditDescription() string {
	return loremIpsumGenerator.Sentence()
}

type action int

const (
	randomUpvote action = iota
	makeRandomPost
	makeRandomComment
	joinRandomSubreddit
	makeRandomSubreddit
	respondToRandomMessage
	checkKarma

	//leaveRandomSubreddit
	//postRandomComment
	//sendRandomMessage
	//upvoteRandomComment
)

var source = rand.NewSource(time.Now().UnixNano()) // Seed for reproducibility
var r = rand.New(source)
var actionGenerator = rand.NewZipf(r, a, b, 6) // Always update this!!!

func randomAction() action {
	return action(actionGenerator.Uint64())
}

func logErr(err error) {
	if err != nil {
		log.Println(err)
	}
}

// An actor representing the reddit server. Accepts requests and sends responses.
type ServerActor struct {
	db            *engine.RedditDB
	numSubreddits int64
	numUsers      int64
	zipfGenerator *rand.Zipf
}

// ServerActor.Receive wraps the engine database functionality
func (s *ServerActor) Receive(ctx actor.Context) {
	switch msg := ctx.Message().(type) {
	case *GetMessagesRequest:
		messages, err := s.db.GetMessages(msg.user1, msg.user2)
		logErr(err)
		if err == nil {
			ctx.Respond(&GetMessagesResponse{messages})
		}
	case *SendMessageRequest:
		_, err := s.db.SendMessage(msg.senderID, msg.receiverID, msg.content)
		logErr(err)
	case *GetCommentsRequest:
		threads, err := s.db.GetComments(msg.postID)
		logErr(err)
		if err == nil {
			ctx.Respond(&GetCommentsResponse{threads})
		}
	case *MakeCommentRequest:
		_, err := s.db.MakeComment(msg.parentThread, msg.content, msg.authorID)
		logErr(err)
	case *ComputeKarmaRequest:
		k, err := s.db.ComputeKarma(msg.userID)
		if err != nil {
			ctx.Respond(&ComputeKarmaResponse{0})
		} else {
			ctx.Respond(&ComputeKarmaResponse{k})
		}
	case *VoteThreadRequest:
		err := s.db.VoteThread(msg.threadID, msg.up)
		logErr(err)

	case *GetTopPostsRequest:
		posts, err := s.db.GetTopPosts(msg.subredditID)
		logErr(err)
		if err == nil {
			ctx.Respond(&GetTopPostsResponse{posts})
		}

	case *MakePostRequest:
		id, err := s.db.MakePost(msg.title, msg.content, msg.subredditID, msg.authorID)
		logErr(err)
		if err == nil {
			ctx.Respond(&MakePostResponse{id})
		}

	case *CreateSubredditRequest:
		//log.Printf("Server got a create request from %v.\n", ctx.Sender().Id)
		//log.Printf("Server got a create request.")
		id, err := s.db.CreateSubreddit(msg.name, msg.description)
		if err == nil {
			s.zipfGenerator = rand.NewZipf(r, a, b, uint64(s.numSubreddits))
			s.numSubreddits++
			//log.Printf("Sender ID: %v\n", ctx.Sender().Id)
			//log.Printf("Trying to respond")
			ctx.Respond(&CreateSubredditResponse{id})
		}
		logErr(err)

	case *JoinSubredditRequest:
		err := s.db.JoinSubreddit(msg.userID, msg.subredditID)
		logErr(err)
		if err == nil {
			ctx.Respond(&JoinSubredditResponse{msg.subredditID})
		}

	case *JoinRandomSubredditRequest:
		// fmt.Printf("Got join request\n")
		randSubreddit := int64(s.zipfGenerator.Uint64()) + 1
		err := s.db.JoinSubreddit(msg.userID, randSubreddit)
		logErr(err)

		if err == nil {
			ctx.Respond(&JoinSubredditResponse{randSubreddit})
		}

	}

}

// An actor to encapsulate a reddit user. They simulate random user activity according
// to a zipf distribution on possible actions (i.e. some actions like upvoting a post
// are very common while other actions like creating a whole new subreddit are rare).
type UserActor struct {
	server              *actor.PID
	uid                 int64
	joinedSubreddits    []int64
	loremIpsumGenerator loremipsum.LoremIpsum
	totalUsers          int64
}

// The tick message type instructs the user to execute a random user action
type Tick struct{}

func (u *UserActor) Receive(ctx actor.Context) {
	switch msg := ctx.Message().(type) {
	case *CreateSubredditResponse: // Join the subreddit we just created
		//log.Println("Got a server response!")
		ctx.Request(u.server, &JoinSubredditRequest{u.uid, msg.id})
	case *JoinSubredditResponse: // Add the subreddit we joined to our list of subreddits
		u.joinedSubreddits = append(u.joinedSubreddits, msg.subredditID)
		//log.Println(len(u.joinedSubreddits))
	case *Tick:
		a := randomAction()
		switch a {
		case respondToRandomMessage:
			// Get a random other user
			receiverID := rand.Intn(int(u.totalUsers)) + 1
			// Get all the previous messages
			_ = ctx.RequestFuture(u.server, &GetMessagesRequest{u.uid, int64(receiverID)}, time.Second)
			// Send a new random message
			ctx.Send(u.server, &SendMessageRequest{u.uid, int64(receiverID), loremIpsumGenerator.Sentence()})

		case checkKarma:
			future := ctx.RequestFuture(u.server, &ComputeKarmaRequest{u.uid}, time.Second)
			_, err := future.Result()
			logErr(err)
		case randomUpvote:
			// Get feed of posts from a random subscribed subreddit
			if len(u.joinedSubreddits) == 0 {
				return
			}
			randomIndex := rand.Intn(len(u.joinedSubreddits))
			randomSubreddit := u.joinedSubreddits[randomIndex]

			future := ctx.RequestFuture(u.server, &GetTopPostsRequest{randomSubreddit}, time.Second)
			response, err := future.Result()
			if err != nil {
				log.Println(err)
				return
			}
			posts := response.(*GetTopPostsResponse).posts
			//log.Println(posts)

			if len(posts) == 0 {
				return
			}

			// Randomly choose a post to upvote
			randomIndex = rand.Intn(len(posts))
			p := posts[randomIndex]

			// Randomly choose whether to upvote or downvote (with a slight bias towards upvoting)
			upvoteChance := rand.Intn(4)
			var upvote bool
			if upvoteChance > 1 {
				upvote = true
			} else {
				upvote = false
			}

			ctx.Send(u.server, &VoteThreadRequest{p.ID, upvote})

		case makeRandomSubreddit:
			name := newSubredditName()
			description := u.loremIpsumGenerator.Sentence()
			//log.Printf("User %v sending a create request\n", ctx.Self().Id)
			ctx.Request(u.server, &CreateSubredditRequest{name, description})

		case joinRandomSubreddit:
			//log.Printf("User %v sending a join request\n", ctx.Self().Id)
			ctx.Request(u.server, &JoinRandomSubredditRequest{u.uid})

		case makeRandomPost:
			// Get a random subreddit you are a member of
			if len(u.joinedSubreddits) > 0 {
				randomIndex := rand.Intn(len(u.joinedSubreddits))

				// Access the random element
				postTo := u.joinedSubreddits[randomIndex]

				postTitle := u.loremIpsumGenerator.Words(3)
				postContent := u.loremIpsumGenerator.Paragraph()

				ctx.Request(u.server, &MakePostRequest{
					postTitle, postContent, postTo, u.uid})
			}
		case makeRandomComment:
			if len(u.joinedSubreddits) == 0 {
				return
			}
			// Get a random subreddit you are a member of
			randomIndex := rand.Intn(len(u.joinedSubreddits))
			selection := u.joinedSubreddits[randomIndex]

			// Get a random hot post from that sub
			future := ctx.RequestFuture(u.server, &GetTopPostsRequest{selection}, time.Second)
			response, err := future.Result()
			if err != nil {
				log.Println(err)
				return
			}
			posts := response.(*GetTopPostsResponse).posts

			if len(posts) == 0 {
				return
			}

			// Randomly choose a post to comment on
			randomIndex = rand.Intn(len(posts))
			p := posts[randomIndex]

			// Pick a comment on that post to respond to
			future = ctx.RequestFuture(u.server, &GetCommentsRequest{p.ID}, time.Second)
			response, err = future.Result()
			if err != nil {
				log.Println(err)
				return
			}
			comments := response.(*GetCommentsResponse).comments

			//Randomly choose a comment
			randomIndex = rand.Intn(len(comments))
			c := comments[randomIndex]

			// Make a random comment
			ctx.Send(u.server, &MakeCommentRequest{c.ID, loremIpsumGenerator.Paragraph(), u.uid})
		}

		/*case *SimulateActivity:
		//fmt.Printf("Simulating activity for %v seconds.\n", msg.numSeconds)
		for i := 0; i < int(msg.numSeconds); i++ {
			a := randomAction()
			switch a {
			case makeRandomSubreddit:
				name := newSubredditName()
				description := u.loremIpsumGenerator.Sentence()
				//fmt.Printf("Sending a create request\n")
				ctx.Send(u.server, &CreateSubredditRequest{name, description})

			case joinRandomSubreddit:
				//fmt.Printf("Sending a join request\n")
				ctx.Send(u.server, &JoinRandomSubredditRequest{u.uid})
			}
			time.Sleep(time.Second)
		}*/
	}
}

/*type Client struct {
	server *actor.PID
}

func (c *Client) Receive(ctx actor.Context) {
	switch ctx.Message().(type) {
	case *ServerResponse:
		log.Println("Got a server response!")
	case *MakeRequest:
		log.Println("Sending a request")
		ctx.Request(c.server, &ServerRequest{})
	}
}

func (s *Server) Receive(ctx actor.Context) {
	switch ctx.Message().(type) {
	case *ServerRequest:
		ctx.Respond(&ServerResponse{})
	}
}

type MakeRequest struct{}
type ServerRequest struct{}
type ServerResponse struct{}

type Server struct{}*/

func main() {
	system := actor.NewActorSystem()

	/*serverProps := actor.PropsFromProducer(func() actor.Actor {
		return &Server{}
	})

	serverPID := system.Root.Spawn(serverProps)
	log.Println(serverPID)

	clientProps := actor.PropsFromProducer(func() actor.Actor {
		return &Client{serverPID}
	})

	clientPID := system.Root.Spawn(clientProps)

	system.Root.Send(clientPID, &MakeRequest{})

	time.Sleep(time.Second)*/

	numUsers := 100
	numInitialSubreddits := 20

	var rdb engine.RedditDB
	rdb.Initialize()
	// Create some initial subreddits to start the simulation with
	for i := 0; i < numInitialSubreddits; i++ {
		name := newSubredditName()
		description := randomSubredditDescription()
		rdb.CreateSubreddit(name, description)
	}

	serverProps := actor.PropsFromProducer(func() actor.Actor {
		return &ServerActor{&rdb, int64(numInitialSubreddits), int64(numUsers),
			rand.NewZipf(r, a, b, uint64(numInitialSubreddits-1))}
	})
	serverPID := system.Root.Spawn(serverProps)

	var users []*actor.PID

	for i := 1; i < numUsers+1; i++ {
		userProps := actor.PropsFromProducer(func() actor.Actor {
			id, err := rdb.RegisterAccount("user"+strconv.Itoa(i),
				"user"+strconv.Itoa(i)+"@gmail.com", "pw"+strconv.Itoa(i))
			logErr(err)
			return &UserActor{server: serverPID, uid: id, loremIpsumGenerator: *loremipsum.New(), totalUsers: int64(numUsers)}
		})
		userPID := system.Root.Spawn(userProps)
		users = append(users, userPID)
	}
	time.Sleep(time.Second)
	/*for _, user := range users {
		system.Root.Send(user, &SimulateActivity{10})
	}*/

	for i := 0; i < 10; i++ {
		for _, user := range users {
			system.Root.Send(user, &Tick{})
		}
		time.Sleep(time.Second)
	}

}
