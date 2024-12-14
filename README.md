# reddit-clone
An implementation of a simplified version of Reddit and simulations for my distributed systems class.

## Usage instructions (Project 1):
- Ensure go, protoactor, and sqlite3 are installed on your system.
- From the reddit-clone/simulator directory, run go get . then go run .

You can use sql queries to inspect the redditdata.db after running the simulation. Examples of useful queries can be found in the engine.go file.

## Usage instructions (Project 2):
- Ensure go, protoactor, sqlite3, and node.js/npm are installed on your system.
- To start the server, cd to the reddit-clone/backend/server directory, run go get . then go run .
- This will start the server listening on port 8080.
- To run the client tester, from a different terminal tab, cd to reddit-clone/backend/clients, run go get . then go run .
- This runs a small protoactor simulation of client side activity to ensure the REST API is working correctly.
- To run the frontend in the browser, cd to rc-frontend. Then run npm install followed by npm run dev -- --open.
- The frontend is a work in progress and does not provide full coverage of the backend API. The client tester does however provide full coverage of the backend API.

