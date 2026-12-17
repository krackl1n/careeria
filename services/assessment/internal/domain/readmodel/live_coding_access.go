package readmodel

import "time"

type LiveCodingAccess struct {
	ServerURL        string
	RoomName         string
	ParticipantToken string
	ExpiresAt        time.Time
}
