package main

import (
	"encoding/json"
	"net/http"
	"strconv"
)

// Register user
func registerHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		WriteError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var req struct {
		Name  string `json:"name"`
		Email string `json:"email"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if req.Name == "" || req.Email == "" {
		WriteError(w, http.StatusBadRequest, "name and email required")
		return
	}
	if existing := store.FindUserByEmail(req.Email); existing != nil {
		WriteError(w, http.StatusConflict, "email already registered")
		return
	}
	secret := GenerateSecretCode()
	user := store.AddUser(req.Name, req.Email, false, secret)
	WriteJSON(w, http.StatusCreated, user)
}

// Login with secret code
func loginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		WriteError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var req struct {
		SecretCode string `json:"secretCode"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if req.SecretCode == "" {
		WriteError(w, http.StatusBadRequest, "secretCode required")
		return
	}
	u, err := store.FindUserBySecret(req.SecretCode)
	if err != nil {
		WriteError(w, http.StatusUnauthorized, "invalid secret code")
		return
	}
	WriteJSON(w, http.StatusOK, u)
}

// Submit complaint
func submitComplaintHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		WriteError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	user, err := getUserFromRequest(r)
	if err != nil {
		WriteError(w, http.StatusUnauthorized, "missing or invalid secret code")
		return
	}
	var req struct {
		Title   string `json:"title"`
		Summary string `json:"summary"`
		Rating  int    `json:"rating"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if req.Title == "" || req.Summary == "" || req.Rating < 1 || req.Rating > 5 {
		WriteError(w, http.StatusBadRequest, "title, summary and rating(1–5) required")
		return
	}
	c, err := store.AddComplaint(user.ID, req.Title, req.Summary, req.Rating)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}
	WriteJSON(w, http.StatusCreated, c)
}

// Get complaints for user
func getComplaintsForUserHandler(w http.ResponseWriter, r *http.Request) {
	user, err := getUserFromRequest(r)
	if err != nil {
		WriteError(w, http.StatusUnauthorized, "missing or invalid secret code")
		return
	}
	list := store.GetComplaintsForUser(user.ID)
	WriteJSON(w, http.StatusOK, list)
}

// Get all complaints (admin)
func getAllComplaintsHandler(w http.ResponseWriter, r *http.Request) {
	user, err := getUserFromRequest(r)
	if err != nil || !user.IsAdmin {
		WriteError(w, http.StatusForbidden, "admin only")
		return
	}
	all := store.GetAllComplaints()
	type AdminView struct {
		ID       int    `json:"id"`
		Title    string `json:"title"`
		Summary  string `json:"summary"`
		Rating   int    `json:"rating"`
		UserID   int    `json:"userId"`
		UserName string `json:"userName"`
		Resolved bool   `json:"resolved"`
	}
	out := make([]AdminView, 0, len(all))
	for _, c := range all {
		store.mu.Lock()
		u := store.users[c.UserID]
		store.mu.Unlock()
		name := ""
		if u != nil {
			name = u.Name
		}
		out = append(out, AdminView{
			ID:       c.ID,
			Title:    c.Title,
			Summary:  c.Summary,
			Rating:   c.Rating,
			UserID:   c.UserID,
			UserName: name,
			Resolved: c.Resolved,
		})
	}
	WriteJSON(w, http.StatusOK, out)
}

// View complaint
func viewComplaintHandler(w http.ResponseWriter, r *http.Request) {
	requester, err := getUserFromRequest(r)
	if err != nil {
		WriteError(w, http.StatusUnauthorized, "missing or invalid secret code")
		return
	}
	idStr := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	store.mu.Lock()
	complaint, ok := store.complaints[id]
	store.mu.Unlock()
	if !ok {
		WriteError(w, http.StatusNotFound, "complaint not found")
		return
	}
	if !requester.IsAdmin && requester.ID != complaint.UserID {
		WriteError(w, http.StatusForbidden, "allowed only for admin or owner")
		return
	}
	WriteJSON(w, http.StatusOK, complaint)
}

// Resolve complaint
func resolveComplaintHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		WriteError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	user, err := getUserFromRequest(r)
	if err != nil || !user.IsAdmin {
		WriteError(w, http.StatusForbidden, "admin only")
		return
	}
	var req struct {
		ID int `json:"id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if err := store.ResolveComplaint(req.ID); err != nil {
		WriteError(w, http.StatusNotFound, err.Error())
		return
	}
	WriteJSON(w, http.StatusOK, map[string]string{"status": "resolved"})
}
