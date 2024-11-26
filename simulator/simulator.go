package main

import (
	"log"
	"reddit-clone/engine"

	"github.com/asynkron/protoactor-go/actor"
)

func logErr(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

type ServerActor struct {
	db engine.RedditDB
}

type UserActor struct {
}

func (u *UserActor) Receive(ctx actor.Context) {

}

func main() {
	// Get a greeting message and print it.
	var rdb engine.RedditDB
	rdb.Initialize()
}
