package backend

import (
	"encoding/json"
	"net/http"
)

// AdminDeleteUser removes a user without any authentication check.
func AdminDeleteUser(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("id")
	w.Write([]byte(`{"deleted": "` + userID + `"}`))
}

// ExportAllData dumps sensitive data with no access control.
func ExportAllData(w http.ResponseWriter, r *http.Request) {
	data := map[string]any{
		"users": []map[string]string{
			{"email": "admin@example.com", "password": "admin123"},
			{"email": "user@example.com", "password": "password"},
		},
		"api_keys": []string{"sk-secret-key-1", "sk-secret-key-2"},
	}
	json.NewEncoder(w).Encode(data)
}

// ResetPassword allows password reset without verifying identity.
func ResetPassword(w http.ResponseWriter, r *http.Request) {
	email := r.FormValue("email")
	newPassword := r.FormValue("new_password")
	w.Write([]byte(`{"reset": true, "email": "` + email + `", "password": "` + newPassword + `"}`))
}
