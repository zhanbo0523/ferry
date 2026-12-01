package transfer

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/zhanbo0523/ferry/internal/store"
)

const (
	ActionUpload   = "upload"
	ActionDownload = "download"
	StatusSuccess  = "success"
	StatusFailed   = "failed"
)

// Record is one upload or download attempt.
// Size is nil when the byte length is unknown, including records created before this field existed.
type Record struct {
	ID         string `json:"id"`
	DeviceID   string `json:"deviceId"`
	DeviceName string `json:"deviceName"`
	Action     string `json:"action"`
	Path       string `json:"path"`
	Status     string `json:"status"`
	Error      string `json:"error"`
	Size       *int64 `json:"size"`
	CreatedAt  string `json:"createdAt"`
}

// Service stores and lists transfer records.
type Service struct {
	store *store.Store
}

func New(st *store.Store) *Service {
	return &Service{store: st}
}

func newID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b[:])
}

// SizePtr returns a pointer to n for optional size fields.
func SizePtr(n int64) *int64 {
	return &n
}

// Add writes a transfer record. errorMsg is empty on success.
// size may be nil when the file length is not known.
func (s *Service) Add(deviceID, action, path, status, errorMsg string, size *int64) (*Record, error) {
	r := &Record{
		ID:        newID(),
		DeviceID:  deviceID,
		Action:    action,
		Path:      path,
		Status:    status,
		Error:     errorMsg,
		Size:      size,
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
	var sizeVal interface{}
	if size != nil {
		sizeVal = *size
	}
	_, err := s.store.DB.Exec(
		`INSERT INTO transfers (id, device_id, action, path, status, error, size, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		r.ID, r.DeviceID, r.Action, r.Path, r.Status, r.Error, sizeVal, r.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("insert transfer: %w", err)
	}
	return r, nil
}

// List returns transfer records, newest first.
func (s *Service) List() ([]Record, error) {
	rows, err := s.store.DB.Query(`
		SELECT t.id, t.device_id, COALESCE(d.name, ''), t.action, t.path, t.status, t.error, t.size, t.created_at
		FROM transfers t
		LEFT JOIN devices d ON d.id = t.device_id
		ORDER BY t.created_at DESC, t.id DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Record
	for rows.Next() {
		var r Record
		var size sql.NullInt64
		if err := rows.Scan(&r.ID, &r.DeviceID, &r.DeviceName, &r.Action, &r.Path, &r.Status, &r.Error, &size, &r.CreatedAt); err != nil {
			return nil, err
		}
		if size.Valid {
			n := size.Int64
			r.Size = &n
		}
		out = append(out, r)
	}
	if out == nil {
		out = []Record{}
	}
	return out, rows.Err()
}
