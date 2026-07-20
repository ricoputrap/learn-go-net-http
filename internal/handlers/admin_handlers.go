package handlers

import "net/http"

// AdminOnly is a sample handler reachable only through the RequireRole(RoleAdmin) middleware.
func AdminOnly(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"message": "welcome, admin"})
}
