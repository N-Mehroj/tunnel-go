package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
)

type Message struct {
	Type string `json:"type"`
	Data string `json:"data"`
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func wsHandler(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("upgrade error:", err)
		return
	}
	defer conn.Close()

	log.Println("Client connected")

	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			log.Println("read error:", err)
			return
		}

		var m Message
		json.Unmarshal(msg, &m)

		switch m.Type {
		case "AUTH":
			log.Println("AUTH token:", m.Data)
			send(conn, "AUTH_OK", "")

		case "PING":
			send(conn, "PONG", "")

		default:
			log.Println("UNKNOWN:", m.Type)
		}
	}
}

func send(conn *websocket.Conn, t, d string) {
	resp := Message{Type: t, Data: d}
	b, _ := json.Marshal(resp)
	conn.WriteMessage(websocket.TextMessage, b)
}

func main() {
	http.HandleFunc("/ws", wsHandler)

	go func() {
		for {
			log.Println("Server alive", time.Now())
			time.Sleep(10 * time.Second)
		}
	}()

	log.Println("Tunnel server started on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
