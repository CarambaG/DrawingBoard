package server

import (
	"encoding/json"
	"log"
	"net/http"
)

type Hub struct {
	clients    map[*Client]bool
	broadcast  chan []byte
	register   chan *Client
	unregister chan *Client
}

func NewHub() *Hub {
	return &Hub{
		broadcast:  make(chan []byte, 256),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		clients:    make(map[*Client]bool),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.clients[client] = true
			log.Printf("Клиент зарегистрирован. Всего: %d", len(h.clients))

			// Отправляем количество пользователей
			userCountMsg := map[string]interface{}{
				"type":  "userCount",
				"count": len(h.clients),
			}
			jsonMsg, _ := json.Marshal(userCountMsg)
			h.broadcastMessage(jsonMsg)

		case client := <-h.unregister:
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.send)
				log.Printf("Клиент отключен. Всего: %d", len(h.clients))

				// Обновляем количество пользователей
				userCountMsg := map[string]interface{}{
					"type":  "userCount",
					"count": len(h.clients),
				}
				jsonMsg, _ := json.Marshal(userCountMsg)
				h.broadcastMessage(jsonMsg)
			}

		case message := <-h.broadcast:
			h.broadcastMessage(message)
		}
	}
}

func (h *Hub) broadcastMessage(message []byte) {
	for client := range h.clients {
		select {
		case client.send <- message:
		default:
			close(client.send)
			delete(h.clients, client)
		}
	}
}

func serveWS(hub *Hub, w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("Ошибка upgrade:", err)
		return
	}

	client := &Client{
		hub:  hub,
		conn: conn,
		send: make(chan []byte, 256),
	}

	hub.register <- client

	go client.writePump()
	go client.readPump()
}
