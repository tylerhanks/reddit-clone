package main

import (
	"fmt"
	"log"
	"reddit-clone/engine"
	"strconv"
	"sync/atomic"
	"time"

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
	makeRandomSubreddit action = iota
	joinRandomSubreddit
	//leaveRandomSubreddit
	//postRandomComment
	//sendRandomMessage
	//upvoteRandomComment
)

var source = rand.NewSource(time.Now().UnixNano()) // Seed for reproducibility
var r = rand.New(source)
var actionGenerator = rand.NewZipf(r, a, b, uint64(joinRandomSubreddit))

func randomAction() action {
	return action(actionGenerator.Uint64())
}

func logErr(err error) {
	if err != nil {
		log.Println(err)
	}
}

type ServerActor struct {
	db            *engine.RedditDB
	numSubreddits int64
	numUsers      int64
	zipfGenerator *rand.Zipf
}

func (s *ServerActor) Receive(ctx actor.Context) {
	switch msg := ctx.Message().(type) {
	case *CreateSubredditRequest:
		fmt.Printf("Got create request\n")
		_, err := s.db.CreateSubreddit(msg.name, msg.description)
		logErr(err)
		s.zipfGenerator = rand.NewZipf(r, a, b, uint64(s.numSubreddits))
		s.numSubreddits++
		//ctx.Send(ctx.Sender(), &CreateSubredditResponse{id})

	case *JoinSubredditRequest:
		fmt.Printf("Got join request\n")
		randSubreddit := int64(s.zipfGenerator.Uint64()) + 1
		err := s.db.JoinSubreddit(msg.userID, randSubreddit)
		logErr(err)
		//ctx.Send(ctx.Sender(), &JoinSubredditResponse{randSubreddit})
	}

}

type UserActor struct {
	server *actor.PID
	uid    int64
}

type SimulateActivity struct {
	numSeconds int64
}

func (u *UserActor) Receive(ctx actor.Context) {
	switch msg := ctx.Message().(type) {
	case *SimulateActivity:
		fmt.Printf("Simulating activity for %v seconds.\n", msg.numSeconds)
		for i := 0; i < int(msg.numSeconds); i++ {
			a := randomAction()
			switch a {
			case makeRandomSubreddit:
				name := newSubredditName()
				description := randomSubredditDescription()
				fmt.Printf("Sending a create request\n")
				ctx.Send(u.server, &CreateSubredditRequest{name, description})

			case joinRandomSubreddit:
				fmt.Printf("Sending a join request\n")
				ctx.Send(u.server, &JoinSubredditRequest{u.uid})
			}
			time.Sleep(time.Second)
		}
	}
}

func main() {
	system := actor.NewActorSystem()

	numUsers := 100
	numInitialSubreddits := 10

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
			return &UserActor{serverPID, id}
		})
		userPID := system.Root.Spawn(userProps)
		users = append(users, userPID)
	}
	time.Sleep(5 * time.Second)
	for _, user := range users {
		system.Root.Send(user, &SimulateActivity{10})
	}

	time.Sleep(15 * time.Second)
}
