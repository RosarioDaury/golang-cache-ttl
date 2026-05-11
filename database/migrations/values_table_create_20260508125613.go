package main

import (
	"database/sql"
	"log"
)

const name = "values_table_create_20260508125613"

func Up(sqlConnection *sql.DB) {
	// up migration
	query := "CREATE TABLE IF NOT EXISTS values_table (id INT AUTO_INCREMENT PRIMARY KEY, name VARCHAR(255) NOT NULL, value VARCHAR(255) NOT NULL, created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP, updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP)"
	_, err := sqlConnection.Exec(query)
	if err != nil {
		log.Println("Error creating values table", err)
		log.Fatal("Failed to create values table")
	}
	log.Println("Values table created")
}

func Down(sqlConnection *sql.DB) {
	// down migration
	query := "DROP TABLE IF EXISTS values"
	_, err := sqlConnection.Exec(query)
	if err != nil {
		log.Println("Error dropping values table", err)
		log.Fatal("Failed to drop values table")
	}
	log.Println("Values table dropped")
}
