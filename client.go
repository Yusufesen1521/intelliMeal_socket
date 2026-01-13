package main

import (
	"encoding/json"
	"log"

	"github.com/gorilla/websocket"
)

// Client WebSocket bağlantısını temsil eden yapı
type Client struct {
	hub  *Hub            // Hub referansı
	conn *websocket.Conn // WebSocket bağlantısı
	send chan []byte     // Mesaj gönderme kanalı
	id   string          // Kullanıcı ID'si
	role string          // Rol: USER veya DOCTOR
}

// readPump Client'tan gelen mesajları okur ve hub'a iletir
func (c *Client) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	for {
		_, messageBytes, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("Bağlantı hatası: %v", err)
			}
			break
		}

		var msg Message
		if err := json.Unmarshal(messageBytes, &msg); err != nil {
			log.Printf("Mesaj parse hatası: %v", err)
			continue
		}

		// Mesajı işle
		c.hub.handleMessage(c, msg)
	}
}

// writePump Client'a mesaj gönderir
func (c *Client) writePump() {
	defer func() {
		c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			if !ok {
				// Hub kanalı kapattı
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			if err := c.conn.WriteMessage(websocket.TextMessage, message); err != nil {
				log.Printf("Mesaj gönderme hatası: %v", err)
				return
			}
		}
	}
}
