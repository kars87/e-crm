package handlers

import (
	"net/http"
)

func GetContacts(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Get all contacts"))
}
