package main

import (
	"math/rand"
	"net/http"
	"time"
)

type PassResponse struct {
	Password string `json:"password"`
	Length   int    `json:"length"`
	Charset  string `json:"charset"`
}

func genPassHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed: ", http.StatusMethodNotAllowed)
		return
	}

}

func passHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed: ", http.StatusMethodNotAllowed)
		return
	}

}

func main() {
	rand.NewSource(time.Now().UnixNano())

	http.HandleFunc("/genpass", passHandler)
	http.HandleFunc("/genpass/", passHandler)
}
