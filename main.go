package main

import (
	"errors"
	"fmt"
	"io"
	"io/ioutil"
	"net/http"
	"os"
)

func main() {
	http.HandleFunc("/", getRoot)
	err := http.ListenAndServe(":8080", nil)
	if errors.Is(err, http.ErrServerClosed) {
		fmt.Println("Server closed.")
	} else if err != nil {
		fmt.Printf("Error starting server: %s\n\n", err.Error())
		os.Exit(1)
	}
}
func getRoot(w http.ResponseWriter, r *http.Request) {
	body, err := ioutil.ReadAll(r.Body)
	if err != nil {
		fmt.Printf("Error reading body: %s\n\n", err.Error())
	}
	fmt.Printf("%s: got / request. body:\n%s\n", body)
	_, err = fmt.Fprint(w, "got the request")
	if err != nil {
		return
	}
	_, err = io.WriteString(w, " hello \n")
	if err != nil {
		return
	}
}
