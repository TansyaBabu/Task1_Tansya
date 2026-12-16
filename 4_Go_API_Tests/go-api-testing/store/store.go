// Package store keeps users and logins in memory.
package store

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"sort"
	"strings"
	"sync"
)

const (
	RoleAdmin  = "admin"
	RoleMember = "member"
)

var ErrEmailTaken = errors.New("email is already used")

// Iterations makes guessing passwords slow. The tests lower it to run fast.
var Iterations = 600_000

type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Role  string `json:"role"`

	salt, hash []byte // lower case, so never sent to a client
}

type Store struct {
	mu       sync.Mutex
	nextID   int
	users    map[int]User
	sessions map[string]int // token -> user ID
}

func New() *Store {
	return &Store{nextID: 1, users: map[int]User{}, sessions: map[string]int{}}
}

func (s *Store) AddUser(name, email, password, role string) (User, error) {
	salt, hash, err := hashPassword(password)
	if err != nil {
		return User{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	email = cleanEmail(email)
	for _, u := range s.users {
		if u.Email == email {
			return User{}, ErrEmailTaken
		}
	}
	u := User{ID: s.nextID, Name: name, Email: email, Role: role, salt: salt, hash: hash}
	s.users[u.ID] = u
	s.nextID++
	return u, nil
}

// CheckPassword returns the user when the email and password are both correct.
func (s *Store) CheckPassword(email, password string) (User, bool) {
	s.mu.Lock()
	var found User
	for _, u := range s.users {
		if u.Email == cleanEmail(email) {
			found = u
		}
	}
	s.mu.Unlock()

	// Also runs for an unknown email, so the time taken does not reveal it.
	hash, err := pbkdf2.Key(sha256.New, password, found.salt, Iterations, 32)
	if err != nil || found.ID == 0 || subtle.ConstantTimeCompare(hash, found.hash) != 1 {
		return User{}, false
	}
	return found, true
}

// ChangePassword saves a new password and logs the user out everywhere.
func (s *Store) ChangePassword(userID int, password string) error {
	salt, hash, err := hashPassword(password)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	u := s.users[userID]
	u.salt, u.hash = salt, hash
	s.users[userID] = u
	for token, id := range s.sessions {
		if id == userID {
			delete(s.sessions, token)
		}
	}
	return nil
}

// StartSession logs a user in and returns the token.
func (s *Store) StartSession(userID int) string {
	token := rand.Text()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sessions[token] = userID
	return token
}

func (s *Store) EndSession(token string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.sessions, token)
}

func (s *Store) UserByToken(token string) (User, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	id, ok := s.sessions[token]
	return s.users[id], ok
}

func (s *Store) Users() []User {
	s.mu.Lock()
	defer s.mu.Unlock()
	list := make([]User, 0, len(s.users))
	for _, u := range s.users {
		list = append(list, u)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].ID < list[j].ID })
	return list
}

func cleanEmail(email string) string { return strings.ToLower(strings.TrimSpace(email)) }

func hashPassword(password string) (salt, hash []byte, err error) {
	salt = make([]byte, 16)
	rand.Read(salt)
	hash, err = pbkdf2.Key(sha256.New, password, salt, Iterations, 32)
	return salt, hash, err
}
