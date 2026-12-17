package app

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	miniogo "github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
	"github.com/krackl1n/careeria/services/file/internal/config"
	"github.com/krackl1n/careeria/services/file/internal/domain/storage"
	"github.com/krackl1n/careeria/services/file/internal/worker"
)

func TestApplicationFileLifecycle(t *testing.T) {
	for _, tc := range []struct {
		name     string
		infected bool
	}{{"clean PDF pinned download and cleanup", false}, {"EICAR is rejected", true}} {
		t.Run(tc.name, func(t *testing.T) {
			endpoint := os.Getenv("FILE_TEST_S3_ENDPOINT")
			clam := os.Getenv("FILE_TEST_CLAMAV_ADDRESS")
			if endpoint == "" || clam == "" {
				t.Skip("FILE_TEST_S3_ENDPOINT and FILE_TEST_CLAMAV_ADDRESS are not set")
			}
			d := newDatabase(t)
			actor := uuid.New()
			path, err := filepath.Abs("../../configs/config.yaml")
			requireError(t, err, nil)
			t.Setenv("FILE_CONFIG_FILE", path)
			t.Setenv("FILE_POSTGRES_CONNECTION_HOST", "127.0.0.1")
			t.Setenv("FILE_POSTGRES_CONNECTION_USER", "postgres")
			t.Setenv("FILE_STORAGE_ENDPOINT", endpoint)
			t.Setenv("FILE_STORAGE_PUBLIC_ENDPOINT", endpoint)
			t.Setenv("FILE_STORAGE_ACCESS_KEY", os.Getenv("FILE_TEST_S3_ACCESS_KEY"))
			t.Setenv("FILE_STORAGE_SECRET_KEY", os.Getenv("FILE_TEST_S3_SECRET_KEY"))
			t.Setenv("FILE_ANTIVIRUS_ADDRESS", clam)
			t.Setenv("FILE_SERVICE_IDENTITIES", fmt.Sprintf(`{"candidate":%q}`, actor.String()))
			cfg, err := config.Load()
			requireError(t, err, nil)
			parsed, err := url.Parse(d.dsn)
			requireError(t, err, nil)
			port, err := strconv.Atoi(parsed.Port())
			requireError(t, err, nil)
			password, _ := parsed.User.Password()
			cfg.Postgres.Connection.Host = parsed.Hostname()
			cfg.Postgres.Connection.Port = port
			cfg.Postgres.Connection.User = parsed.User.Username()
			cfg.Postgres.Connection.Password = password
			cfg.Postgres.Connection.Database = strings.TrimPrefix(parsed.Path, "/")
			cfg.Logger.Level = "error"
			if tc.infected {
				p := cfg.Purposes["candidate_resume"]
				p.AllowedMIMETypes = append(p.AllowedMIMETypes, "text/plain")
				cfg.Purposes["candidate_resume"] = p
			}
			cfg.Storage.Bucket = "file-test-" + strings.ReplaceAll(uuid.NewString(), "-", "")
			cfg.Storage.Timeout = time.Second
			cfg.Storage.SettleDelay = 10 * time.Millisecond
			cfg.Cleanup.OperationTimeout = time.Second
			cfg.Cleanup.Lease = 10 * time.Second
			cfg.Antivirus.Timeout = 2 * time.Second
			cfg.Check.InspectionTimeout = 3 * time.Second
			cfg.Retention.WriteGrace = time.Second
			cfg.Upload.SessionTTL = 5 * time.Second
			cfg.Upload.UploadURLTTL = 3 * time.Second
			cfg.Worker.PollInterval = 20 * time.Millisecond
			cfg.Worker.CheckRetryDelay = 20 * time.Millisecond
			cfg.Worker.OperationTimeout = 5 * time.Second
			cfg.RetryBase = 20 * time.Millisecond
			cfg.RetryMax = time.Second
			deps, err := NewDependencies(t.Context(), cfg)
			requireError(t, err, nil)
			t.Cleanup(func() { _ = deps.Close() })
			app, err := New(deps)
			requireError(t, err, nil)
			server, err := app.GRPCServer()
			requireError(t, err, nil)
			listener := bufconn.Listen(1024 * 1024)
			done := make(chan error, 1)
			go func() { done <- server.GRPC().Serve(listener) }()
			t.Cleanup(func() { server.GRPC().Stop(); _ = listener.Close(); <-done })
			conn, err := grpc.NewClient(
				"passthrough:///file-integration",
				grpc.WithTransportCredentials(insecure.NewCredentials()),
				grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return listener.Dial() }),
			)
			requireError(t, err, nil)
			t.Cleanup(func() { _ = conn.Close() })
			checkService, err := app.Check()
			requireError(t, err, nil)
			cleanupService, err := app.Cleanup()
			requireError(t, err, nil)
			pool, err := worker.New(checkService, cleanupService, cfg.Worker, deps.Logger)
			requireError(t, err, nil)
			background, cancel := context.WithCancel(t.Context())
			workerDone := make(chan error, 1)
			go func() { workerDone <- pool.Start(background) }()
			t.Cleanup(func() {
				cancel()
				ctx, stop := context.WithTimeout(context.Background(), time.Second)
				defer stop()
				requireError(t, pool.Shutdown(ctx), nil)
				requireError(t, <-workerDone, nil)
			})
			ctx, stop := context.WithTimeout(metadata.NewOutgoingContext(t.Context(), metadata.Pairs("x-principal-sub", actor.String())), 15*time.Second)
			defer stop()
			uploads := pb.NewFileUploadServiceClient(conn)
			bindings := pb.NewFileBindingServiceClient(conn)
			payload := []byte("%PDF-1.7\nminimal file service integration fixture\n%%EOF")
			if tc.infected {
				payload = []byte("X5O!P%@AP[4\\PZX54(P^)7CC)7}$EICAR-STANDARD-ANTIVIRUS-TEST-FILE!$H+H*")
			}
			size := int64(len(payload))
			digest := sha256.Sum256(payload)
			sha := hex.EncodeToString(digest[:])
			started, err := uploads.BeginUpload(
				ctx,
				&pb.BeginUploadRequest{
					OperationId:       uuid.NewString(),
					OwnerIdentityId:   uuid.NewString(),
					Purpose:           "candidate_resume",
					DeclaredFilename:  "resume.pdf",
					ResourceType:      "resume_version",
					ResourceId:        uuid.NewString(),
					DeclaredSizeBytes: &size,
					DeclaredSha256:    &sha,
				},
			)
			requireError(t, err, nil)
			if started.FirstPart == nil {
				t.Fatal("first part URL missing")
			}
			put, err := http.NewRequestWithContext(ctx, started.FirstPart.Method, started.FirstPart.Url, bytes.NewReader(payload))
			requireError(t, err, nil)
			result, err := http.DefaultClient.Do(put)
			requireError(t, err, nil)
			body, _ := io.ReadAll(result.Body)
			_ = result.Body.Close()
			if result.StatusCode != http.StatusOK {
				t.Fatalf("upload HTTP status = %d: %s", result.StatusCode, body)
			}
			complete, err := uploads.CompleteUpload(
				ctx,
				&pb.CompleteUploadRequest{
					UploadSessionId:        started.Upload.Session.Id,
					ExpectedSessionVersion: started.Upload.Session.Version,
					ExpectedFileVersion:    started.Upload.File.Version,
				},
			)
			requireError(t, err, nil)
			fileID, err := uuid.Parse(complete.Upload.File.Id)
			requireError(t, err, nil)
			stored, err := d.files.GetByID(ctx, fileID)
			requireError(t, err, nil)
			session, err := d.sessions.GetByID(ctx, uuid.MustParse(complete.Upload.Session.Id))
			requireError(t, err, nil)
			replayed, err := deps.Storage.CompleteMultipart(ctx, storage.Multipart{ObjectKey: stored.StorageObjectKey, UploadID: session.MultipartUploadID, OperationID: session.ID})
			requireError(t, err, nil)
			if replayed.VersionID != stored.StorageVersionID {
				t.Fatal("lost completion response resolved to another object version")
			}
			var observed *pb.GetUploadResponse
			for {
				observed, err = uploads.GetUpload(ctx, &pb.GetUploadRequest{UploadSessionId: started.Upload.Session.Id})
				requireError(t, err, nil)
				state := observed.Upload.File.State
				if state == pb.FileState_FILE_STATE_READY || state == pb.FileState_FILE_STATE_REJECTED {
					break
				}
				select {
				case <-ctx.Done():
					t.Fatal("file checks did not finish", ctx.Err())
				case <-time.After(20 * time.Millisecond):
				}
			}
			if tc.infected {
				if observed.Upload.File.State != pb.FileState_FILE_STATE_REJECTED || observed.Upload.File.RejectionCode != "MALWARE_DETECTED" {
					t.Fatalf("malware result = %v", observed.Upload.File)
				}
				_, err := bindings.GetDownloadURL(ctx, &pb.GetDownloadURLRequest{FileId: fileID.String(), BindingId: observed.Upload.Binding.Id})
				if status.Code(err) != codes.FailedPrecondition {
					t.Fatalf("malware download error = %v", err)
				}
			} else {
				if observed.Upload.File.State != pb.FileState_FILE_STATE_READY || observed.Upload.File.Verified.Sha256 != sha {
					t.Fatalf("verified result = %v", observed.Upload.File)
				}
				core, err := miniogo.NewCore(
					endpoint,
					&miniogo.Options{Region: cfg.Storage.Region, Creds: credentials.NewStaticV4(cfg.Storage.AccessKey, cfg.Storage.SecretKey, "")},
				)
				requireError(t, err, nil)
				_, err = core.Client.PutObject(
					ctx,
					cfg.Storage.Bucket,
					stored.StorageObjectKey,
					strings.NewReader("unverified replacement"),
					int64(len("unverified replacement")),
					miniogo.PutObjectOptions{},
				)
				requireError(t, err, nil)
				download, err := bindings.GetDownloadURL(ctx, &pb.GetDownloadURLRequest{FileId: fileID.String(), BindingId: observed.Upload.Binding.Id})
				requireError(t, err, nil)
				get, err := http.NewRequestWithContext(ctx, http.MethodGet, download.Url, nil)
				requireError(t, err, nil)
				reply, err := http.DefaultClient.Do(get)
				requireError(t, err, nil)
				got, err := io.ReadAll(reply.Body)
				_ = reply.Body.Close()
				requireError(t, err, nil)
				if reply.StatusCode != 200 || !bytes.Equal(got, payload) {
					t.Fatal("download used unverified latest version")
				}
				unsigned := *get.URL
				unsigned.RawQuery = ""
				req, err := http.NewRequestWithContext(ctx, http.MethodGet, unsigned.String(), nil)
				requireError(t, err, nil)
				reply, err = http.DefaultClient.Do(req)
				requireError(t, err, nil)
				_ = reply.Body.Close()
				if reply.StatusCode != http.StatusForbidden {
					t.Fatalf("private object accepted anonymous download: %d", reply.StatusCode)
				}
			}
			_, err = bindings.ReleaseBinding(
				ctx,
				&pb.ReleaseBindingRequest{
					FileId:                 fileID.String(),
					BindingId:              observed.Upload.Binding.Id,
					OperationId:            uuid.NewString(),
					ExpectedFileVersion:    observed.Upload.File.Version,
					ExpectedBindingVersion: observed.Upload.Binding.Version,
				},
			)
			requireError(t, err, nil)
			for {
				state, err := uploads.GetFileStatus(ctx, &pb.GetFileStatusRequest{FileId: fileID.String(), BindingId: observed.Upload.Binding.Id})
				requireError(t, err, nil)
				if state.File.State == pb.FileState_FILE_STATE_DELETED {
					break
				}
				select {
				case <-ctx.Done():
					t.Fatal("file cleanup did not finish", ctx.Err())
				case <-time.After(20 * time.Millisecond):
				}
			}
			verifier, err := miniogo.NewCore(
				endpoint,
				&miniogo.Options{Region: cfg.Storage.Region, Creds: credentials.NewStaticV4(cfg.Storage.AccessKey, cfg.Storage.SecretKey, "")},
			)
			requireError(t, err, nil)
			for version := range verifier.Client.ListObjects(ctx, cfg.Storage.Bucket, miniogo.ListObjectsOptions{Prefix: stored.StorageObjectKey, Recursive: true, WithVersions: true}) {
				requireError(t, version.Err, nil)
				if version.Key == stored.StorageObjectKey {
					t.Fatal("cleanup retained an object version or delete marker")
				}
			}
			rc, err := deps.Storage.Open(ctx, storage.Object{Key: stored.StorageObjectKey, VersionID: stored.StorageVersionID})
			if err == nil {
				_ = rc.Close()
				t.Fatal("deleted pinned version still exists")
			}
		})
	}
}
