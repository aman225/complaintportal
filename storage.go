package main

import (
	"errors"
	"sync"
	"time"
)

type Storage struct {
	mu             sync.Mutex
	users          map[int]*User
	complaints     map[int]*Complaint
	userIDSeq      int
	complaintIDSeq int
}

var store = &Storage{
	users:      make(map[int]*User),
	complaints: make(map[int]*Complaint),
}

func (s *Storage) FindUserBySecret(secret string) (*User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, u := range s.users {
		if u.SecretCode == secret {
			return u, nil
		}
	}
	return nil, errors.New("invalid secret code")
}

func (s *Storage) FindUserByEmail(email string) *User {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, u := range s.users {
		if u.Email == email {
			return u
		}
	}
	return nil
}

func (s *Storage) AddUser(name, email string, isAdmin bool, secretCode string) *User {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.userIDSeq++
	user := &User{
		ID:         s.userIDSeq,
		SecretCode: secretCode,
		Name:       name,
		Email:      email,
		Complaints: make([]int, 0),
		IsAdmin:    isAdmin,
	}
	s.users[user.ID] = user
	return user
}

func (s *Storage) AddComplaint(userID int, title, summary string, rating int) (*Complaint, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	u, ok := s.users[userID]
	if !ok {
		return nil, errors.New("user not found")
	}

	s.complaintIDSeq++
	c := &Complaint{
		ID:        s.complaintIDSeq,
		UserID:    userID,
		Title:     title,
		Summary:   summary,
		Rating:    rating,
		CreatedAt: time.Now(),
		Resolved:  false,
	}
	s.complaints[c.ID] = c

	u.Complaints = append(u.Complaints, c.ID)
	return c, nil
}

func (s *Storage) GetComplaintsForUser(userID int) []*Complaint {
	s.mu.Lock()
	defer s.mu.Unlock()
	list := make([]*Complaint, 0)
	for _, c := range s.complaints {
		if c.UserID == userID {
			list = append(list, c)
		}
	}
	return list
}

func (s *Storage) GetAllComplaints() []*Complaint {
	s.mu.Lock()
	defer s.mu.Unlock()
	list := make([]*Complaint, 0)
	for _, c := range s.complaints {
		list = append(list, c)
	}
	return list
}

func (s *Storage) ResolveComplaint(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, ok := s.complaints[id]
	if !ok {
		return errors.New("complaint not found")
	}
	c.Resolved = true
	c.ResolvedAt = time.Now()
	return nil
}
