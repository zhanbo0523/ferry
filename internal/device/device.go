package device

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/zhanbo0523/ferry/internal/store"
)

const (
	StatusActive = "active"
	StatusBanned = "banned"
	maxNameRunes = 64
)

var (
	ErrInvalidName  = errors.New("invalid_name")
	ErrNotFound     = errors.New("device_not_found")
	ErrAlreadyExists = errors.New("device_exists")
)

// Device is a registered visitor or host browser.
type Device struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	IP         string `json:"ip"`
	UserAgent  string `json:"userAgent"`
	Status     string `json:"status"`
	CreatedAt  string `json:"createdAt"`
	LastSeenAt string `json:"lastSeenAt"`
}

// Service manages device registration, lookup and ban state.
type Service struct {
	store *store.Store
}

func New(st *store.Store) *Service {
	return &Service{store: st}
}

// NewID returns a 32-character hex device ID.
func NewID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b[:])
}

func validateName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > maxNameRunes {
		return "", ErrInvalidName
	}
	return name, nil
}

// Register creates a new device and returns it.
func (s *Service) Register(name, ip, ua string) (*Device, error) {
	name, err := validateName(name)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	d := &Device{
		ID:         NewID(),
		Name:       name,
		IP:         ip,
		UserAgent:  ua,
		Status:     StatusActive,
		CreatedAt:  now,
		LastSeenAt: now,
	}
	_, err = s.store.DB.Exec(
		`INSERT INTO devices (id, name, ip, user_agent, status, created_at, last_seen_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		d.ID, d.Name, d.IP, d.UserAgent, d.Status, d.CreatedAt, d.LastSeenAt,
	)
	if err != nil {
		return nil, fmt.Errorf("insert device: %w", err)
	}
	return d, nil
}

// Get returns a device by ID.
func (s *Service) Get(id string) (*Device, error) {
	if id == "" {
		return nil, ErrNotFound
	}
	d := &Device{}
	err := s.store.DB.QueryRow(
		`SELECT id, name, ip, user_agent, status, created_at, last_seen_at FROM devices WHERE id = ?`,
		id,
	).Scan(&d.ID, &d.Name, &d.IP, &d.UserAgent, &d.Status, &d.CreatedAt, &d.LastSeenAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return d, nil
}

// List returns all devices, most recently seen first.
func (s *Service) List() ([]Device, error) {
	rows, err := s.store.DB.Query(
		`SELECT id, name, ip, user_agent, status, created_at, last_seen_at
		 FROM devices ORDER BY last_seen_at DESC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Device
	for rows.Next() {
		var d Device
		if err := rows.Scan(&d.ID, &d.Name, &d.IP, &d.UserAgent, &d.Status, &d.CreatedAt, &d.LastSeenAt); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	if out == nil {
		out = []Device{}
	}
	return out, rows.Err()
}

// Touch updates last seen time, IP and user agent.
func (s *Service) Touch(id, ip, ua string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := s.store.DB.Exec(
		`UPDATE devices SET ip = ?, user_agent = ?, last_seen_at = ? WHERE id = ?`,
		ip, ua, now, id,
	)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// Ban sets the device status to banned. Takes effect immediately on the next request.
func (s *Service) Ban(id string) error {
	return s.setStatus(id, StatusBanned)
}

// Unban restores a banned device. The same device ID remains valid.
func (s *Service) Unban(id string) error {
	return s.setStatus(id, StatusActive)
}

func (s *Service) setStatus(id, status string) error {
	res, err := s.store.DB.Exec(`UPDATE devices SET status = ? WHERE id = ?`, status, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// IsBanned reports whether the device is currently banned.
// Missing devices are treated as not banned (caller should treat them as unregistered).
func (s *Service) IsBanned(id string) (bool, error) {
	d, err := s.Get(id)
	if errors.Is(err, ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return d.Status == StatusBanned, nil
}
