package helpers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type ChatMessage struct {
	UserId  string `json:"userId"`
	Content string `json:"content"`
}

func RequestBodyToJson(r *http.Request) ChatMessage {
	defer func(body io.ReadCloser) {
		err := body.Close()
		if err != nil {

		}
	}(r.Body)
	raw, _ := io.ReadAll(r.Body)
	fmt.Println("Raw body:", string(raw)) // see exactly what's sent

	// Reset the body so the decoder can read it again
	r.Body = io.NopCloser(bytes.NewReader(raw))
	body := r.Body
	var msg ChatMessage
	if err := json.NewDecoder(body).Decode(&msg); err != nil {
		fmt.Println("Error reading body:\n" + err.Error())
		if err == io.EOF {
			fmt.Println("EOF Reached msg: " + msg.UserId + "   " + msg.Content)
			return msg
		}
		return ChatMessage{}
	}
	fmt.Println("Decoded: ", msg)
	return msg
}
