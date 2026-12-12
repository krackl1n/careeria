package clamav

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"testing"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/file/internal/domain"
	"github.com/krackl1n/careeria/services/file/internal/domain/check"
	"github.com/krackl1n/careeria/services/file/internal/domain/storage"
)

type memoryObjects struct {
	body   []byte
	opened chan storage.Object
}

func (m memoryObjects) Open(_ context.Context, o storage.Object) (io.ReadCloser, error) {
	m.opened <- o
	return io.NopCloser(bytes.NewReader(m.body)), nil
}

func TestCheck(t *testing.T) {
	for _, tc := range []struct {
		name   string
		reply  string
		limit  int64
		status check.Status
		err    error
	}{
		{"clean", "stream: OK\x00", 100, check.Passed, nil},
		{"infected", "stream: Eicar-Signature FOUND\x00", 100, check.Failed, nil},
		{"scanner error", "stream: internal failure ERROR\x00", 100, "", ErrUnavailable},
		{"malformed", "OK\x00", 100, "", ErrUnavailable},
		{"truncated reply", "stream: OK", 100, "", ErrUnavailable},
		{"stream limit", "", 2, "", domain.ErrContentRejected},
	} {
		t.Run(tc.name, func(t *testing.T) {
			listener, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			defer listener.Close()
			done := make(chan []byte, 1)
			go func() {
				conn, err := listener.Accept()
				if err != nil {
					done <- nil
					return
				}
				defer conn.Close()
				_ = conn.SetDeadline(time.Now().Add(time.Second))
				r := bufio.NewReader(conn)
				command, err := r.ReadString(0)
				if err != nil || command != "zINSTREAM\x00" {
					done <- nil
					return
				}
				var result []byte
				for {
					var n uint32
					if err := binary.Read(r, binary.BigEndian, &n); err != nil {
						done <- nil
						return
					}
					if n == 0 {
						break
					}
					if n > 1024 {
						done <- nil
						return
					}
					chunk := make([]byte, n)
					if _, err := io.ReadFull(r, chunk); err != nil {
						done <- nil
						return
					}
					result = append(result, chunk...)
				}
				_, _ = io.WriteString(conn, tc.reply)
				done <- result
			}()
			objects := memoryObjects{body: []byte("test object bytes"), opened: make(chan storage.Object, 1)}
			client, err := New(
				Config{Address: listener.Addr().String(), Timeout: time.Second, MaxStreamBytes: tc.limit, ChunkBytes: 4, MaxReplyBytes: 1024},
				objects,
			)
			if err != nil {
				t.Fatal(err)
			}
			object := storage.Object{Key: "opaque-key", VersionID: "pinned-version"}
			got, err := client.Check(t.Context(), object, check.Antivirus, uuid.New())
			if !errors.Is(err, tc.err) || got.Status != tc.status {
				t.Fatalf("result = %#v, error = %v", got, err)
			}
			if (<-objects.opened) != object {
				t.Fatal("scanner read another object version")
			}
			received := <-done
			if tc.limit > int64(len(objects.body)) && !bytes.Equal(received, objects.body) {
				t.Fatalf("streamed bytes = %q", received)
			}
			if tc.status == check.Failed && got.Code != "MALWARE_DETECTED" {
				t.Fatal("unsafe scanner signature exposed")
			}
		})
	}
}

func TestPing(t *testing.T) {
	for _, tc := range []struct {
		name    string
		reply   string
		invalid bool
	}{{"ready", "PONG\x00", false}, {"unexpected", "ERROR\x00", true}, {"truncated", "PONG", true}} {
		t.Run(tc.name, func(t *testing.T) {
			listener, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			defer listener.Close()
			done := make(chan struct{})
			go func() {
				defer close(done)
				conn, err := listener.Accept()
				if err != nil {
					return
				}
				defer conn.Close()
				_ = conn.SetDeadline(time.Now().Add(time.Second))
				cmd, _ := bufio.NewReader(conn).ReadString(0)
				if cmd == "zPING\x00" {
					_, _ = io.WriteString(conn, tc.reply)
				}
			}()
			client, err := New(
				Config{Address: listener.Addr().String(), Timeout: time.Second, MaxStreamBytes: 100, ChunkBytes: 4, MaxReplyBytes: 1024},
				memoryObjects{},
			)
			if err != nil {
				t.Fatal(err)
			}
			err = client.Ping(t.Context())
			if (err != nil) != tc.invalid {
				t.Fatal(err)
			}
			<-done
		})
	}
}
