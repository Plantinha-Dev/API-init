package model

type Cliente struct {
	ID       int    `json:"id"`
	Nome     string `json:"nome"`
	Telefone int    `json:"telefone"`
	Endereco string `json:"endereco"`
	Numero   int    `json:"numero"`
	Email    string `json:"email"`
}
