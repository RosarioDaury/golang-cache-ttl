package database

import (
	"database/sql"
	"errors"
	"fmt"
	"inmemorycache/configs"
	"log"
	"strings"
	"sync"

	_ "github.com/go-sql-driver/mysql"
)

var (
	db        *sql.DB
	once      sync.Once
	initError error
	ready     chan bool
)

var config = configs.LoadConfig()

func init() {
	ready = make(chan bool)
}

func InitializeDB() error {
	log.Println("InitializeDB: Starting initialization...")

	once.Do(func() {
		defer close(ready) // Always close the channel when done

		var err error
		dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true",
			config.DBConfig.DBUser,
			config.DBConfig.DBPassword,
			config.DBConfig.DBHost,
			config.DBConfig.DBPort,
			config.DBConfig.DBName)

		db, err = sql.Open("mysql", dsn) // Use = not :=
		if err != nil {
			initError = err
			log.Println("InitializeDB: Failed to open database:", err)
			return
		}

		err = db.Ping()
		if err != nil {
			initError = err
			log.Println("InitializeDB: Failed to ping database:", err)
			return
		}

		err = createMigrationTable(db)
		if err != nil {
			initError = err
			log.Println("InitializeDB: Failed to create migration table:", err)
			return
		}

		log.Println("✓ Migration table ready")
	})

	<-ready // Wait for initialization to complete
	if initError != nil {
		log.Println("InitializeDB: Returning error:", initError)
	}

	return initError
}

func GetDB() *sql.DB {
	<-ready
	log.Println("Getting database")
	if db == nil {
		log.Println("Database not connected")
		InitializeDB()
		return db
	}
	return db
}

func CloseDB() error {
	<-ready
	if db == nil {
		return nil
	}

	return db.Close()
}

func createMigrationTable(db *sql.DB) error {
	log.Println("Creating migration table...")
	if db == nil {
		log.Println("Database not connected")
		return errors.New("database not connected")
	}

	query := "CREATE TABLE IF NOT EXISTS migrations (id INT AUTO_INCREMENT PRIMARY KEY, name VARCHAR(255) NOT NULL, applied_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP)"
	_, err := db.Exec(query)
	if err != nil {
		log.Println("✗ Error creating migration table", err)
		return err
	}
	log.Println("✓ Migration table created")
	return nil
}

type WhereArgs struct {
	Column string
	Value  interface{}
}

type SortArgs struct {
	Column string
	Order  string
}

func Select(table string, columns []string, whereArgs []WhereArgs, sortArgs []SortArgs) (*sql.Rows, error) {
	<-ready
	db := GetDB()
	if db == nil {
		return nil, errors.New("database not connected")
	}
	whereClause := []string{}
	for _, whereArg := range whereArgs {
		whereClause = append(whereClause, fmt.Sprintf("%s = %v", whereArg.Column, whereArg.Value))
	}
	sortClause := []string{}
	for _, sortArg := range sortArgs {
		sortClause = append(sortClause, fmt.Sprintf("%s %s", sortArg.Column, sortArg.Order))
	}
	query := fmt.Sprintf("SELECT %s FROM %s WHERE %s ORDER BY %s", strings.Join(columns, ", "), table, strings.Join(whereClause, " AND "), strings.Join(sortClause, ", "))

	rows, err := db.Query(query)
	if err != nil {
		log.Println("Error selecting from database", err)
		return nil, err
	}
	log.Println("Selected from database", rows)
	return rows, nil
}

type Values struct {
	Columns []string
	Values  []string
}

func Insert(table string, values Values) (int64, error) {
	db := GetDB()
	if db == nil {
		return 0, errors.New("database not connected")
	}

	query := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)", table, strings.Join(values.Columns, ", "), strings.Join(values.Values, ", "))

	result, err := db.Exec(query)

	if err != nil {
		log.Println("Error inserting into database", err)
		return 0, err
	}
	log.Println("Inserted into database", result)
	return result.LastInsertId()
}
