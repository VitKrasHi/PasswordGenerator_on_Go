package main

import (
	"encoding/json"
	"math/rand"
	"net/http"
	"time"
)

type PassResponse struct {
	Password string `json:"password"`
	Length   int    `json:"length"`
	Charset  string `json:"charset"`
}

func errJSON(w http.ResponseWriter, mass string, statCode int) {
	w.WriteHeader(statCode)
	errResp := map[string]string{"error": mass}
	json.NewEncoder(w).Encode(errResp)
}

func genPassHandler(length int) string {
	charset := "abcdefghigklmnopqrstuvwxyzABCDEFGHIGKLMNOPQRSTUVWXYZ0123456789"
	password := make([]byte, length)

	for c := range password {
		password[c] = charset[rand.Intn(len(charset))]
	}

	return string(password)
}

func passHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		errJSON(w, "Method not allowed: ", http.StatusMethodNotAllowed)
		return
	}

}

func main() {
	rand.NewSource(time.Now().UnixNano())

	http.HandleFunc("/genpass", passHandler)
	http.HandleFunc("/genpass/", passHandler)
}
