package application

import (
	"database/sql"
	"fmt"
	_ "github.com/go-sql-driver/mysql"
	"log"
)

func NewMySQL(env *Env) *sql.DB {
	dsn := fmt.Sprintf("%s:%s@tcp(%s)/%s?parseTime=true", env.DbUsername, env.DbPassword, env.DbHost, env.DbName)
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal(err)
	}
	if err = db.Ping(); err != nil {
		log.Fatal(err)
	}
	if err = initSchema(db); err != nil {
		log.Fatalf("init schema failed: %v", err)
	}
	log.Println("Connection to MysqlDB.")
	return db
}

func CloseMysqlDBConnection(db *sql.DB) {
	err := db.Close()
	if err != nil {
		log.Fatal(err)
	}
	log.Println("Connection to MysqlDB closed.")
}

func initSchema(db *sql.DB) error {
	//TODO move to script
	query := `
	CREATE TABLE IF NOT EXISTS ToDoItem (
		id INT AUTO_INCREMENT PRIMARY KEY,
		description TEXT NOT NULL,
		due_date DATETIME
	);`
	_, err := db.Exec(query)
	return err
}
