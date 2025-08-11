package main

import (
	"Go-chat-server/database"
	"Go-chat-server/helpers"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"os"
)

func main() {
	http.HandleFunc("/", getRoot)
	err := http.ListenAndServe(":8080", nil)
	fmt.Print("server up and running and listening on port 8080\n")
	if errors.Is(err, http.ErrServerClosed) {
		fmt.Println("Server closed.")
	} else if err != nil {
		fmt.Printf("Error starting server: %s\n\n", err.Error())
		os.Exit(1)
	}
}
func getRoot(w http.ResponseWriter, r *http.Request) {
	db := database.ConnectDb()
	defer func(db *sql.DB) {
		err := db.Close()
		if err != nil {

		}
	}(db)
	messageInfo := helpers.RequestBodyToJson(r)
	database.InsertMessage(db, messageInfo.Content, messageInfo.UserId)
	w.WriteHeader(http.StatusOK)
}
