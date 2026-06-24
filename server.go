package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"time"
)

var messageStore *CapStore[Message] = NewCapStore[Message](10)
var pubsub *PubSub = NewPubSub()

func getMessages(lastUpdateUnix int64) []Message {
	messages := messageStore.Copy()

	// filter for unseen messages
	n := 0
	for _, x := range messages {
		if x.CreatedAt > lastUpdateUnix {
			messages[n] = x
			n++
		}
	}

	return messages[:n]
}

// handle message writes
func handleMessage(w http.ResponseWriter, r *http.Request) {
	var request MessageRequest
	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		slog.Error("invalid json", "err", err)
		return
	}

	// make an id
	b := make([]byte, 16)
	rand.Read(b)
	s := hex.EncodeToString(b)

	// create message
	messageStore.Add(Message{
		Id:        "id_" + s,
		Text:      request.Text,
		CreatedAt: time.Now().UnixMilli(),
	})
	pubsub.Pub()

	// OK
	w.WriteHeader(http.StatusNoContent)
	slog.Info("message added", "msg", request.Text)
}

// handle message reads
func handlePoll(w http.ResponseWriter, r *http.Request) {
	ch, done := pubsub.Sub()
	defer done()

	for {
		// parse request
		lastUpdate := r.URL.Query().Get("lastUpdate")
		lastUpdateUnix, _ := strconv.ParseInt(lastUpdate, 10, 64)

		if updates := getMessages(lastUpdateUnix); len(updates) > 0 {
			json.NewEncoder(w).Encode(updates)
			return
		}

		select {
		case <-ch:
		case <-r.Context().Done():
			return
		case <-time.After(30 * time.Second):
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}
}

func main() {
	fs := http.FileServer(http.Dir("./static/"))

	http.Handle("/", fs)
	http.HandleFunc("POST /message", handleMessage)
	http.HandleFunc("POST /poll", handlePoll)

	slog.Info("starting on http://localhost:8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		slog.Error("failed to start server", "err", err)
	}
	slog.Info("stopped")
}
