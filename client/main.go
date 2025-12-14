package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gorilla/websocket"
)

type Message struct {
	Type string `json:"type"`
	Data string `json:"data"`
}

func send(conn *websocket.Conn, t, d string) {
	msg := Message{Type: t, Data: d}
	b, _ := json.Marshal(msg)
	conn.WriteMessage(websocket.TextMessage, b)
}

func main() {
	serverURL := "ws://localhost:8080/ws"
	token := "demo-token"

	if len(os.Args) > 1 {
		serverURL = os.Args[1]
	}

	conn, _, err := websocket.DefaultDialer.Dial(serverURL, http.Header{})
	if err != nil {
		log.Fatal("connect error:", err)
	}
	defer conn.Close()

	log.Println("Connected to server")

	send(conn, "AUTH", token)

	go func() {
		for {
			_, msg, err := conn.ReadMessage()
			if err != nil {
				log.Fatal(err)
			}

			var m Message
			json.Unmarshal(msg, &m)

			log.Println("SERVER:", m.Type)
		}
	}()

	for {
		send(conn, "PING", "")
		time.Sleep(5 * time.Second)
	}
}
