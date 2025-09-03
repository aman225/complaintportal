package main

import "time"

type User struct {
	ID         int    `json:"id"`
	SecretCode string `json:"secretCode"`
	Name       string `json:"name"`
	Email      string `json:"email"`
	Complaints []int  `json:"complaints"`
	IsAdmin    bool   `json:"isAdmin"`
}

type Complaint struct {
	ID         int       `json:"id"`
	UserID     int       `json:"userId"`
	Title      string    `json:"title"`
	Summary    string    `json:"summary"`
	Rating     int       `json:"rating"`
	CreatedAt  time.Time `json:"createdAt"`
	Resolved   bool      `json:"resolved"`
	ResolvedAt time.Time `json:"resolvedAt,omitempty"`
}
