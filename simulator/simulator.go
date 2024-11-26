package main

import (
	"log"
	"reddit-clone/engine"

	"math/rand"

	"github.com/asynkron/protoactor-go/actor"
	"github.com/go-loremipsum/loremipsum"
)

var newRedditID = 1
var loremIpsumGenerator = loremipsum.New()

func newSubredditName() string {
	res := "r/subreddit" + string(newRedditID)
	newRedditID++
	return res
}

func randomSubredditDescription() string {
	return loremIpsumGenerator.Sentence()
}

type action int

const (
	makeRandomSubreddit action = iota
	joinRandomSubreddit
	leaveRandomSubreddit
	postRandomComment
	sendRandomMessage
	upvoteRandomComment
)

var actionGenerator = *rand.NewZipf(&rand.Rand{}, 1.1, 2.7, uint64(upvoteRandomComment))

func randomAction() action {
	return action(actionGenerator.Uint64())
}

func logErr(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

type ServerActor struct {
	db        engine.RedditDB
	simulator *actor.PID
}

func (s *ServerActor) Receive(ctx actor.Context) {
	switch msg := ctx.Message().(type) {
	case *RegisterAccountRequest:
		id, err := s.db.RegisterAccount(msg.username, msg.email, msg.password)
		logErr(err)
		ctx.Send(ctx.Sender(), RegisterAccountResponse{id})

	case *CreateSubredditRequest:
		id, err := s.db.CreateSubreddit(msg.name, msg.description)
		logErr(err)
		ctx.Send(s.simulator, IncrementMessage{})
		ctx.Send(ctx.Sender(), CreateSubredditResponse{id})

	case *JoinSubredditRequest:
		err := s.db.JoinSubreddit(msg.userID, msg.subredditID)
		logErr(err)
	}

}

type IncrementMessage struct{}

type ZipfSimulator struct {
	numSubreddits int64
	distr         rand.Zipf
}

func (s *ZipfSimulator) Receive(ctx actor.Context) {
	switch ctx.Message().(type) {
	case *IncrementMessage:
		s.numSubreddits += 1
		s.distr = *rand.NewZipf(&rand.Rand{}, 1.1, 2.7, uint64(s.numSubreddits-1))
	}
}

// Get a random subreddit according to the Zipf distribution
func (s *ZipfSimulator) zipfRandomSubreddit() int64 {
	if s.numSubreddits == 0 {
		return 0
	}
	return int64(s.distr.Uint64()) + 1
}

type UserActor struct {
	server    *actor.PID
	uid       int64
	simulator *actor.PID
	numUsers  int64
}

type SimulateActivity struct {
	numSeconds int64
}

func (u *UserActor) Receive(ctx actor.Context) {
	switch msg := ctx.Message().(type) {
	case SimulateActivity:
		for i := 0; i < int(msg.numSeconds); i++ {
			a := randomAction()
			switch a {
			case makeRandomSubreddit:

			}
		}
	}
}

type UserSpawner struct {
	maxUsers int64
}

func (u *UserSpawner) spawnUsers() {

}

func main() {
	system := actor.NewActorSystem()

	simulatorProps := actor.PropsFromProducer(func() actor.Actor {
		return &ZipfSimulator{0, *rand.NewZipf(&rand.Rand{}, 1.1, 2.7, 0)}
	})
	simulatorPID := system.Root.Spawn(simulatorProps)

	var rdb engine.RedditDB
	rdb.Initialize()
	serverProps := actor.PropsFromProducer(func() actor.Actor {
		return &ServerActor{rdb, simulatorPID}
	})
	serverPID := system.Root.Spawn(serverProps)

	var users []*actor.PID

	const numUsers = 10
	for i := 0; i < numUsers; i++ {
		userProps := actor.PropsFromProducer(func() actor.Actor {
			id, err := rdb.RegisterAccount("user"+string(i),
				"user"+string(i)+"@gmail.com", "pw"+string(i))
			logErr(err)
			return &UserActor{serverPID, id, simulatorPID, numUsers}
		})
		userPID := system.Root.Spawn(userProps)
		users = append(users, userPID)
	}
	for _, user := range users {

	}
}
