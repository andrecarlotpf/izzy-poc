package model

type TicketInfo struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	Cpf        string `json:"cpf"`
	Used       bool   `json:"used" `
	Showdate   string `json:"showdate"`
	Created_At string `json:"created_at"`
	Updated_At string `json:"updated_at"`
}
