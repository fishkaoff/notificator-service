package models

type Message struct {
	Product string `json:"product"`
	Phone   string `json:"phone"`
	Name    string `json:"name"`
}

type RequestBody struct {
	ChatID    string `json:"chat_id"`
	ThreadID  string `json:"message_thread_id"`
	ParseMode string `json:"parse_mode"`
	Text      string `json:"text"`
}
