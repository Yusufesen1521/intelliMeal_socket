package main

import (
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	// CORS için tüm originlere izin ver (production'da kısıtlanmalı)
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

// serveWs WebSocket bağlantısını başlatır
// Bağlantı parametreleri: ?id=xxx&role=USER|DOCTOR
func serveWs(hub *Hub, w http.ResponseWriter, r *http.Request) {
	// Query parametrelerini al
	id := r.URL.Query().Get("id")
	role := r.URL.Query().Get("role")

	// Parametre kontrolü
	if id == "" || role == "" {
		http.Error(w, "id ve role parametreleri gerekli", http.StatusBadRequest)
		return
	}

	// Rol kontrolü
	if role != "USER" && role != "DOCTOR" {
		http.Error(w, "role USER veya DOCTOR olmalı", http.StatusBadRequest)
		return
	}

	// WebSocket'e yükselt
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade hatası: %v", err)
		return
	}

	// Yeni client oluştur
	client := &Client{
		hub:  hub,
		conn: conn,
		send: make(chan []byte, 256),
		id:   id,
		role: role,
	}

	// Client'ı hub'a kaydet
	hub.register <- client

	// Goroutine'leri başlat
	go client.writePump()
	go client.readPump()
}

func main() {
	hub := newHub()
	go hub.run()

	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		serveWs(hub, w, r)
	})

	// Health check endpoint
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	port := ":1020"
	log.Printf("WebSocket sunucusu başlatılıyor: %s", port)
	log.Printf("WebSocket endpoint: ws://localhost%s/ws?id=xxx&role=USER|DOCTOR", port)

	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatal("Sunucu hatası: ", err)
	}
}
