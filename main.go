package main

import (
	"encoding/json"
	"io/ioutil"
	"net/http"
)

//echo-севрер (net/http)

func echoHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	body, err := ioutil.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Ошибка чтения тела", http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write(body)
}

//API с JSON (net/http)

type User struct {
	Name string `json:"name,omitempty"`
}
type UserJson struct {
	Message string `json:"message,omitempty"`
}

func nameHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var user User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, "Неправильный запрос!", http.StatusBadRequest)
		return
	}
	userJson := UserJson{
		Message: "Привет, " + user.Name,
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(userJson)
}

func main() {
	http.HandleFunc("/echo", echoHandler)
	http.HandleFunc("/name", nameHandler)
	http.ListenAndServe(":8185", nil)
}
