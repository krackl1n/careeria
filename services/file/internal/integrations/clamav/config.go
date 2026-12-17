package clamav

import (
	"fmt"
	"math"
	"net"
	"time"
)

type Config struct {
	Address        string
	Timeout        time.Duration
	MaxStreamBytes int64
	ChunkBytes     int
	MaxReplyBytes  int
}

func (c Config) Validate() error {
	if _, _, err := net.SplitHostPort(c.Address); err != nil {
		return fmt.Errorf("ClamAV address: %w", err)
	}
	if c.Timeout <= 0 || c.MaxStreamBytes <= 0 || c.MaxStreamBytes == math.MaxInt64 || c.ChunkBytes <= 0 || c.ChunkBytes > 1024*1024 || c.MaxReplyBytes < 32 || c.MaxReplyBytes > 1024*1024 {
		return fmt.Errorf("ClamAV timeout and bounded stream/chunk/reply sizes are required")
	}
	return nil
}
