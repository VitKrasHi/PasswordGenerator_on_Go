package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"strconv"
	"strings"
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

func genPass(length int) string {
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

	w.Header().Set("Content-Type", "application/json")

	length := 12
	path := r.URL.Path

	if path != "/genpass" {
		lenStr := strings.TrimPrefix(path, "/genpass/")
		if lenStr != "" {
			parsLen, err := strconv.Atoi(lenStr)
			if err != nil {
				errJSON(w, "Length would be a number: ", http.StatusBadRequest)
				return
			}

			if parsLen < 1 {
				errJSON(w, "Length would be less then 0: ", http.StatusBadRequest)
				return
			}

			if parsLen > 100 {
				errJSON(w, "Length would be more then 100: ", http.StatusBadRequest)
				return
			}

			length = parsLen
		}
	}

	password := genPass(length)

	response := PassResponse{
		Password: password,
		Length:   length,
		Charset:  "a-zA-Z0-9",
	}

	json.NewEncoder(w).Encode(response)
}

func main() {
	rand.NewSource(time.Now().UnixNano())

	http.HandleFunc("/genpass", passHandler)
	http.HandleFunc("/genpass/", passHandler)

	fmt.Println("Password generator is started!")
	fmt.Println("Address: http://localhost:8000")

	if err := http.ListenAndServe(":8000", nil); err != nil {
		fmt.Println("Error: ", err)
	}
}
