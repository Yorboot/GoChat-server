package database

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"strconv"
)
import (
	_ "github.com/go-sql-driver/mysql"
)

func ConnectDb() *sql.DB {
	db, err := sql.Open("mysql", "root:@tcp(127.0.0.1:3306)/gochat")
	if err != nil {
		panic(err)
	}
	return db
}
func InsertMessage(db *sql.DB, content string, userId string) {
	fmt.Print("userid: ", userId)
	userIdInt, err := strconv.Atoi(userId)
	if err != nil {
		fmt.Printf("Error converting userId to int: %s\n", err.Error())
	}
	insertResult, err := db.ExecContext(context.Background(), "INSERT INTO `messages` (`user_id`,`content`) VALUES(?,?)", userIdInt, content)
	if err != nil {
		log.Fatalf("impossible insert teacher: %s", err)
	}
	id, err := insertResult.LastInsertId()
	if err != nil {
		log.Fatalf("impossible to retrieve last inserted id: %s", err)
	}
	log.Printf("inserted id: %d", id)
}
