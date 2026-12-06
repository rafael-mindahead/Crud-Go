package main

import (
	"database/sql"
	"log"

	_ "modernc.org/sqlite"
)

var db *sql.DB

func conectarBanco() {
	var err error
	db, err = sql.Open("sqlite", "./contatos.db")
	if err != nil {
		log.Fatal(err)
	}
	if err = db.Ping(); err != nil {
		log.Fatal(err)
	}
	log.Println("Banco funfando")
}
func criarTabela() {
	query := `
	CREATE TABLE IF NOT EXISTS contatos (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		nome TEXT NOT NULL,
		idade INTEGER NOT NULL,
		cidade TEXT NOT NULL,
		altura REAL NOT NULL
	);
	`
	_, err := db.Exec(query)
	if err != nil {
		log.Fatal(err)
	}
	log.Println("Tabela funfando")
}
