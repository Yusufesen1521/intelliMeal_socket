package main

// Message WebSocket üzerinden gönderilen/alınan mesaj yapısı
type Message struct {
	Type   string `json:"type"`              // Mesaj tipi: generated, approved, user_generated_plan, 200
	UserID string `json:"user_id,omitempty"` // Kullanıcı ID'si (opsiyonel)
}

// ConnectMessage Bağlantı kurulurken gönderilen mesaj yapısı
type ConnectMessage struct {
	ID   string `json:"id"`   // Kullanıcı ID'si
	Role string `json:"role"` // Rol: USER veya DOCTOR
}
