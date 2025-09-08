package models

import (
	"net/netip"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

// server.go
type VirtualServerType struct {
	ID         int64   `json:"id"`
	Name       string  `json:"name"`
	HourlyRate float64 `json:"hourly_rate"`
}

type VirtualServer struct {
	ID                 pgtype.UUID `json:"id"`
	Name               string      `json:"name"`
	Region             string      `json:"region"`
	TypeID             int64       `json:"type_id"`
	Status             string      `json:"status"`
	CreatedAt          time.Time   `json:"created_at"`
	UpdatedAt          time.Time   `json:"updated_at"`
	StartTime          time.Time   `json:"start_time"`
	TotalActiveSeconds int64       `json:"total_active_seconds"`
	IP                 *netip.Addr `json:"ip"`
	Mu                 sync.Mutex
}

type VirtualServerLog struct {
	ID        int64     `json:"id"`
	ServerID  int64     `json:"server_id"`
	EventType string    `json:"event_type"`
	Timestamp time.Time `json:"timestamp"`
	Details   string    `json:"details"`
}

var VirtualServersMap map[pgtype.UUID]*VirtualServer

func init() {
	VirtualServersMap = make(map[pgtype.UUID]*VirtualServer)
}
