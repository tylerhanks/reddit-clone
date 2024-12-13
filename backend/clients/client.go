package main

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strconv"
	"sync/atomic"
	"time"

	"math/rand"

	"github.com/asynkron/protoactor-go/actor"
	"github.com/go-loremipsum/loremipsum"
)

const url = "http://localhost:8080"

var newRedditID atomic.Uint64

// Parameters for zipf
const a = 1.1
const b = 2.7

func newSubredditName() string {
	newRedditID.Add(1)
	res := "subreddit" + strconv.Itoa(int(newRedditID.Load()))
	return res
}

type action int

// Enumeration of the possible actions users can take.
const (
	randomUpvote action = iota
	makeRandomPost
	makeRandomComment
	//joinRandomSubreddit
	makeRandomSubreddit
	sendRandomMessage
	checkKarma
)

// Simulate a zipf distribution of user activity
var source = rand.NewSource(time.Now().UnixNano())
var r = rand.New(source)
var actionGenerator = rand.NewZipf(r, a, b, uint64(checkKarma))

func randomAction() action {
	return action(actionGenerator.Uint64())
}

func logErr(err error) {
	if err != nil {
		log.Println(err)
	}
}

type ClientActor struct {
	client              *http.Client
	uid                 int64
	totalUsers          int64
	loremIpsumGenerator *loremipsum.LoremIpsum
	joinedSubreddits    []int64
	sessionToken        string
}

type Tick struct{}
type Register struct {
	username string
}

// Get a random subredditID from the list of subreddits provided by the server
func getRandomSubredditID(client http.Client) int64 {
	req, err := http.NewRequest("GET", url+"/subreddits/recent", nil)
	if err != nil {
		log.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		log.Fatal("bad server response")
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatal(err)
	}
	var res []map[string]interface{}

	if err := json.Unmarshal(body, &res); err != nil {
		log.Fatal(err)
	}
	randomIndex := rand.Intn(len(res))

	return int64(res[randomIndex]["id"].(float64))
}

func getRandomSubredditName(client http.Client) string {
	req, err := http.NewRequest("GET", url+"/subreddits/recent", nil)
	if err != nil {
		log.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		log.Fatal("bad server response")
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatal(err)
	}
	var res []map[string]interface{}

	if err := json.Unmarshal(body, &res); err != nil {
		log.Fatal(err)
	}
	randomIndex := rand.Intn(len(res))

	return res[randomIndex]["name"].(string)
}

func getRandomPostID(client http.Client, subredditName string) int64 {
	req, err := http.NewRequest("GET", url+"/subreddits/popularposts/"+subredditName, nil)
	if err != nil {
		log.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		log.Fatal("bad server response")
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatal(err)
	}
	var res map[string]interface{}

	if err := json.Unmarshal(body, &res); err != nil {
		log.Fatal(err)
	}
	posts, ok := res["posts"].([]interface{})
	if !ok {
		log.Println("Type conversion failed.")
		log.Println(posts)
	}
	if len(posts) == 0 {
		return 0
	}
	randomIndex := rand.Intn(len(posts))

	return int64(posts[randomIndex].(map[string]interface{})["id"].(float64))
}

func getRandomThreadID(client http.Client) int64 {
	req, err := http.NewRequest("GET", url+"/threadids", nil)
	if err != nil {
		log.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		log.Fatal("bad server response")
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatal(err)
	}
	var res []int64

	if err := json.Unmarshal(body, &res); err != nil {
		log.Fatal(err)
	}

	return int64(rand.Intn(len(res)))
}

func (u *ClientActor) Receive(ctx actor.Context) {
	switch msg := ctx.Message().(type) {
	case *Tick:
		a := randomAction()
		switch a {
		case randomUpvote:
			// Get a random thread
			randomThreadID := int(getRandomThreadID(*u.client))
			req, err := http.NewRequest("POST", url+"/protected/threads/upvote/"+strconv.Itoa(randomThreadID), nil)
			if err != nil {
				log.Fatal(err)
			}
			req.Header.Set("Authorization", "Bearer "+u.sessionToken)

			_, err = u.client.Do(req)
			if err != nil {
				log.Fatal(err)
			}
			log.Printf("User %v upvoted thread %v", u.uid, randomThreadID)

		case sendRandomMessage:
			receiverID := rand.Intn(int(u.totalUsers))
			messageInput := map[string]interface{}{
				"receiver_id": receiverID,
				"content":     u.loremIpsumGenerator.Sentence(),
			}
			jsonData, err := json.Marshal(messageInput)
			if err != nil {
				log.Fatal(err)
			}
			req, err := http.NewRequest("POST", url+"/protected/messages/send", bytes.NewBuffer(jsonData))
			if err != nil {
				log.Fatal(err)
			}
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+u.sessionToken)

			_, err = u.client.Do(req)
			if err != nil {
				log.Fatal(err)
			}
			log.Printf("User %v sent a message to user %v\n", u.uid, receiverID)

		case makeRandomComment:
			randomSubredditName := getRandomSubredditName(*u.client)
			randomPostID := getRandomPostID(*u.client, randomSubredditName)

			// If the subreddit has no posts, take no action
			// TODO: maybe change this to making a post
			if randomPostID == 0 {
				return
			}

			commentInput := map[string]interface{}{
				"content": u.loremIpsumGenerator.Sentence(),
			}
			jsonData, err := json.Marshal(commentInput)
			if err != nil {
				log.Fatal(err)
			}
			req, err := http.NewRequest("POST", url+"/protected/subreddits/comment/"+strconv.Itoa(int(randomPostID)), bytes.NewBuffer(jsonData))
			if err != nil {
				log.Fatal(err)
			}
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+u.sessionToken)

			_, err = u.client.Do(req)
			if err != nil {
				log.Fatal(err)
			}
			log.Printf("User %v made a comment on post %v in subreddit %v\n", u.uid, randomPostID, randomSubredditName)

		case makeRandomPost:
			randomSubredditID := getRandomSubredditID(*u.client)
			postInput := map[string]interface{}{
				"title":   u.loremIpsumGenerator.Words(3),
				"content": u.loremIpsumGenerator.Paragraph(),
			}
			jsonData, err := json.Marshal(postInput)
			if err != nil {
				log.Fatal(err)
			}
			req, err := http.NewRequest("POST", url+"/protected/subreddits/post/"+strconv.Itoa(int(randomSubredditID)), bytes.NewBuffer(jsonData))
			if err != nil {
				log.Fatal(err)
			}
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+u.sessionToken)

			_, err = u.client.Do(req)
			if err != nil {
				log.Fatal(err)
			}
			log.Printf("User %v made a post in subreddit %v\n", u.uid, randomSubredditID)

		case makeRandomSubreddit:
			subName := newSubredditName()
			subDesc := u.loremIpsumGenerator.Words(5)
			newSub := map[string]interface{}{
				"name":        subName,
				"description": subDesc,
			}
			jsonData, err := json.Marshal(newSub)
			if err != nil {
				log.Fatal(err)
			}
			req, err := http.NewRequest("POST", url+"/protected/subreddits/create", bytes.NewBuffer(jsonData))
			if err != nil {
				log.Fatal(err)
			}
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+u.sessionToken)

			_, err = u.client.Do(req)
			if err != nil {
				log.Fatal(err)
			}
			log.Printf("User %v created %v\n", u.uid, newSub["name"])

		case checkKarma:
			req, err := http.NewRequest("GET", url+"/protected/me/karma", nil)
			if err != nil {
				log.Fatal(err)
			}
			req.Header.Set("Authorization", "Bearer "+u.sessionToken)

			resp, err := u.client.Do(req)
			if err != nil {
				log.Fatal(err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != 200 {
				log.Fatal("bad server response")
			}

			body, err := io.ReadAll(resp.Body)
			if err != nil {
				log.Fatal(err)
			}
			var res map[string]interface{}

			if err := json.Unmarshal(body, &res); err != nil {
				log.Fatal(err)
			}
			karma := res["karma"]
			log.Printf("User %v checked their %v karma\n", u.uid, karma)

		}
	case *Register:
		// Register a new user
		authInput := map[string]interface{}{
			"username": msg.username,
			"password": "1234",
		}
		jsonData, err := json.Marshal(authInput)
		if err != nil {
			log.Fatal(err)
		}

		req, err := http.NewRequest("POST", url+"/register", bytes.NewBuffer(jsonData))
		if err != nil {
			log.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")

		resp, err := u.client.Do(req)
		if err != nil {
			log.Fatal(err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != 200 {
			log.Fatal("bad server response")
		}

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			log.Fatal(err)
		}
		var res map[string]interface{}

		if err := json.Unmarshal(body, &res); err != nil {
			log.Fatal(err)
		}
		userData := res["data"].(map[string]interface{})
		u.uid = int64(userData["id"].(float64))

		// Log the new user in
		req, err = http.NewRequest("POST", url+"/login", bytes.NewBuffer(jsonData))
		if err != nil {
			log.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")

		resp, err = u.client.Do(req)
		if err != nil {
			log.Fatal(err)
		}

		// Set the user session authorization token provided by the server
		defer resp.Body.Close()

		if resp.StatusCode != 200 {
			log.Fatal("bad server response")
		}

		body, err = io.ReadAll(resp.Body)
		if err != nil {
			log.Fatal(err)
		}

		if err := json.Unmarshal(body, &res); err != nil {
			log.Fatal(err)
		}

		u.sessionToken = res["token"].(string)
		log.Printf("User %v has sessiontoken %v", u.uid, u.sessionToken)
	}
}

func main() {
	system := actor.NewActorSystem()

	numUsers := 10

	var users []*actor.PID

	client := &http.Client{}

	for i := 1; i <= numUsers; i++ {
		userProps := actor.PropsFromProducer(func() actor.Actor {
			return &ClientActor{client: client, totalUsers: int64(numUsers), loremIpsumGenerator: loremipsum.New()}
		})
		userPID := system.Root.Spawn(userProps)
		users = append(users, userPID)
	}
	time.Sleep(time.Second)

	// Make all the users register
	for i, user := range users {
		system.Root.Send(user, &Register{username: "user" + strconv.Itoa(i)})
	}
	time.Sleep(time.Second)

	// Make all the users take random actions for 10 seconds
	for i := 0; i < 10; i++ {
		for _, user := range users {
			system.Root.Send(user, &Tick{})
		}
		time.Sleep(time.Second)
	}
	time.Sleep(time.Second)

	/*url := "http://localhost:8080"
	resp, err := http.Get(url + "/subreddits/recent")
	if err != nil {
		log.Fatal(err)
	}

	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)

	var ms []jsonMap

	if err := json.Unmarshal(body, &ms); err != nil {
		log.Fatal(err)
	}

	log.Println(ms[0]["description"])

	registerInput := jsonMap{
		"username": "user1",
		"password": "1234",
	}

	jsonData, err := json.Marshal(registerInput)
	if err != nil {
		log.Fatal(err)
	}

	req, err := http.NewRequest("POST", url+"/register", bytes.NewBuffer(jsonData))
	if err != nil {
		log.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err = client.Do(req)
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()

	log.Println(resp.StatusCode)*/

}
