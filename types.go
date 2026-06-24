package main

type Message struct {
	Id        string
	Text      string
	CreatedAt int64 // unix time
}

type MessageRequest struct {
	Text string
}
