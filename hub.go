package main

import (
	"encoding/json"
	"log"
	"sync"
)

// Hub tüm client bağlantılarını yöneten merkezi yapı
type Hub struct {
	users      map[string]*Client // USER rolündeki clientlar (id -> client)
	doctor     *Client            // Tek DOCTOR bağlantısı
	register   chan *Client       // Yeni bağlantı kaydı
	unregister chan *Client       // Bağlantı kaldırma
	mu         sync.RWMutex       // Thread-safe erişim için mutex
}

// newHub yeni bir Hub oluşturur
func newHub() *Hub {
	return &Hub{
		users:      make(map[string]*Client),
		register:   make(chan *Client),
		unregister: make(chan *Client),
	}
}

// run Hub'ın ana döngüsü
func (h *Hub) run() {
	for {
		select {
		case client := <-h.register:
			h.registerClient(client)

		case client := <-h.unregister:
			h.unregisterClient(client)
		}
	}
}

// registerClient Yeni client kaydı yapar
func (h *Hub) registerClient(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if client.role == "DOCTOR" {
		// Zaten bir DOCTOR varsa bağlantıyı reddet
		if h.doctor != nil {
			log.Printf("DOCTOR bağlantısı reddedildi: Zaten bir DOCTOR bağlı")
			errorMsg := Message{Type: "error", UserID: "Zaten bir DOCTOR bağlı"}
			msgBytes, _ := json.Marshal(errorMsg)
			client.send <- msgBytes
			close(client.send)
			return
		}
		h.doctor = client
		log.Printf("DOCTOR bağlandı: %s", client.id)
	} else {
		h.users[client.id] = client
		log.Printf("USER bağlandı: %s", client.id)
	}

	// 200 mesajı gönder
	successMsg := Message{Type: "200"}
	msgBytes, _ := json.Marshal(successMsg)
	client.send <- msgBytes
}

// unregisterClient Client kaydını siler
func (h *Hub) unregisterClient(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if client.role == "DOCTOR" {
		if h.doctor == client {
			h.doctor = nil
			log.Printf("DOCTOR ayrıldı: %s", client.id)
		}
	} else {
		if _, ok := h.users[client.id]; ok {
			delete(h.users, client.id)
			log.Printf("USER ayrıldı: %s", client.id)
		}
	}
	close(client.send)
}

// handleMessage Gelen mesajları işler ve yönlendirir
func (h *Hub) handleMessage(sender *Client, msg Message) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	switch msg.Type {
	case "generated":
		// USER "generated" gönderdiğinde DOCTOR'a "user_generated_plan" + user_id gönder
		if sender.role == "USER" && h.doctor != nil {
			response := Message{
				Type:   "user_generated_plan",
				UserID: sender.id,
			}
			msgBytes, _ := json.Marshal(response)
			h.doctor.send <- msgBytes
			log.Printf("USER %s 'generated' gönderdi -> DOCTOR'a 'user_generated_plan' iletildi", sender.id)
		}

	case "approved":
		// DOCTOR "approved" + user_id gönderdiğinde ilgili USER'a "approved" gönder
		if sender.role == "DOCTOR" && msg.UserID != "" {
			if user, ok := h.users[msg.UserID]; ok {
				response := Message{Type: "approved"}
				msgBytes, _ := json.Marshal(response)
				user.send <- msgBytes
				log.Printf("DOCTOR 'approved' gönderdi -> USER %s'e iletildi", msg.UserID)
			} else {
				log.Printf("USER bulunamadı: %s", msg.UserID)
			}
		}
	}
}
