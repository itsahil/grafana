package backend

import (
	"database/sql"
	"fmt"
	"net/http"
)

// LookupUserByName demonstrates SQL injection via string concatenation.
// NEVER use this pattern in production code.
func LookupUserByName(db *sql.DB, username string) (*sql.Row, error) {
	query := fmt.Sprintf("SELECT id, email, password_hash FROM users WHERE username = '%s'", username)
	return db.QueryRow(query), nil
}

// SearchUsersHandler is an HTTP handler vulnerable to SQL injection.
func SearchUsersHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := r.URL.Query().Get("name")
		query := "SELECT * FROM users WHERE name LIKE '%" + name + "%'"
		rows, err := db.Query(query)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		for rows.Next() {
			var id int
			var email string
			_ = rows.Scan(&id, &email)
			fmt.Fprintf(w, "User: %d - %s\n", id, email)
		}
	}
}
