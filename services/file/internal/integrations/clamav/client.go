package clamav

import (
	"bufio"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/file/internal/domain"
	"github.com/krackl1n/careeria/services/file/internal/domain/check"
	"github.com/krackl1n/careeria/services/file/internal/domain/storage"
)

var ErrUnavailable = errors.New("antivirus scanner unavailable")

type ObjectReader interface {
	Open(context.Context, storage.Object) (io.ReadCloser, error)
}

type Client struct {
	cfg     Config
	objects ObjectReader
}

func New(cfg Config, objects ObjectReader) (*Client, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if objects == nil {
		return nil, fmt.Errorf("pinned object reader is required")
	}
	return &Client{cfg: cfg, objects: objects}, nil
}

func (c *Client) Check(ctx context.Context, o storage.Object, kind check.Type, operationID uuid.UUID) (check.Outcome, error) {
	if kind != check.Antivirus || operationID == uuid.Nil {
		return check.Outcome{}, fmt.Errorf("scan request: %w", domain.ErrInvalid)
	}
	ctx, cancel := context.WithTimeout(ctx, c.cfg.Timeout)
	defer cancel()
	object, err := c.objects.Open(ctx, o)
	if err != nil {
		return check.Outcome{}, fmt.Errorf("read bytes for antivirus: %w", err)
	}
	defer object.Close()
	conn, err := c.connect(ctx)
	if err != nil {
		return check.Outcome{}, err
	}
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { _ = conn.Close(); _ = object.Close() })
	defer stop()
	writer := bufio.NewWriter(conn)
	if _, err := writer.WriteString("zINSTREAM\x00"); err != nil {
		return check.Outcome{}, scannerError(ctx, err)
	}
	buffer := make([]byte, c.cfg.ChunkBytes)
	var total int64
	for {
		n, readErr := object.Read(buffer)
		total += int64(n)
		if total > c.cfg.MaxStreamBytes {
			return check.Outcome{}, fmt.Errorf("antivirus stream limit: %w", domain.ErrContentRejected)
		}
		if n > 0 {
			var length [4]byte
			binary.BigEndian.PutUint32(length[:], uint32(n))
			if _, err := writer.Write(length[:]); err != nil {
				return check.Outcome{}, scannerError(ctx, err)
			}
			if _, err := writer.Write(buffer[:n]); err != nil {
				return check.Outcome{}, scannerError(ctx, err)
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return check.Outcome{}, fmt.Errorf("read antivirus stream: %w", readErr)
		}
	}
	if _, err := writer.Write([]byte{0, 0, 0, 0}); err != nil {
		return check.Outcome{}, scannerError(ctx, err)
	}
	if err := writer.Flush(); err != nil {
		return check.Outcome{}, scannerError(ctx, err)
	}
	reply, err := bufio.NewReader(io.LimitReader(conn, int64(c.cfg.MaxReplyBytes)+1)).ReadString(0)
	if err != nil || len(reply) > c.cfg.MaxReplyBytes {
		return check.Outcome{}, scannerError(ctx, ErrUnavailable)
	}
	reply = strings.TrimSuffix(reply, "\x00")
	if reply == "stream: OK" {
		return check.Outcome{Status: check.Passed}, nil
	}
	if strings.HasPrefix(reply, "stream: ") && strings.HasSuffix(reply, " FOUND") {
		return check.Outcome{Status: check.Failed, Code: "MALWARE_DETECTED"}, nil
	}
	return check.Outcome{}, scannerError(ctx, ErrUnavailable)
}

func (c *Client) connect(ctx context.Context) (net.Conn, error) {
	d := net.Dialer{Timeout: c.cfg.Timeout}
	conn, err := d.DialContext(ctx, "tcp", c.cfg.Address)
	if err != nil {
		return nil, scannerError(ctx, err)
	}
	if deadline, ok := ctx.Deadline(); ok {
		if err := conn.SetDeadline(deadline); err != nil {
			_ = conn.Close()
			return nil, scannerError(ctx, err)
		}
	}
	return conn, nil
}

func (c *Client) Ping(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, c.cfg.Timeout)
	defer cancel()
	conn, err := c.connect(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	if _, err := io.WriteString(conn, "zPING\x00"); err != nil {
		return scannerError(ctx, err)
	}
	reply, err := bufio.NewReader(io.LimitReader(conn, 32)).ReadString(0)
	if err != nil || reply != "PONG\x00" {
		return scannerError(ctx, ErrUnavailable)
	}
	return nil
}

func scannerError(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return fmt.Errorf("clamd request: %w", ctx.Err())
	}
	return fmt.Errorf("clamd protocol: %w", errors.Join(ErrUnavailable, err))
}
