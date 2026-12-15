package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

func scenarioLoadReport() {
	raw, err := os.ReadFile(".local/scenario-audit.json")
	must(err)
	must(json.Unmarshal(raw, &scenarios))
	raw, err = os.ReadFile(".local/scenario-http-checks.json")
	must(err)
	must(json.Unmarshal(raw, &rows))
}
func scenarioCleanupAudit() {
	initialize()
	scenarioLoadReport()
	defer scenarioReports()
	actor := scenarioFileActor("candidate")
	uploads := "careeria.file.v1.FileUploadService"
	bindings := "careeria.file.v1.FileBindingService"
	route := methodRoute(uploads, "GetUploadOperation")
	ready := false
	for attempt := 0; attempt < 30; attempt++ {
		request, err := requestFor(route, object{"operation_id": uuid.NewString()}, token(actor, ""))
		must(err)
		actual, _, err := execute(request, false)
		if err == nil && actual == 404 {
			ready = true
			break
		}
		time.Sleep(250 * time.Millisecond)
	}
	scenarioAssert(ready, "File service not ready for cleanup audit")
	s := scenario("file", "F10")
	s.Status = "PARTIAL"
	s.Note = ""
	scenarioCheck("file", "F10", "Физическая очистка реальных байтов и multipart проверена в отдельном прогоне: session TTL=30s, upload URL TTL=10s, grace=30s, worker poll=1s; затем восстановлены обычные настройки", func() {
		owner := fixture["owner"]
		o := scenarioUploadFile("candidate", "candidate_resume", "resume_version", owner, "cleanup-scenario.pdf", []byte("%PDF-1.4\nPhysical cleanup test\n%%EOF\n"))
		f, b := field(o, "file"), field(o, "binding")
		scenarioAssert(f["state"] == "FILE_STATE_READY", "очищаемый файл не READY")
		key := scenarioSQL("file", fmt.Sprintf("SELECT storage_object_key FROM public.files WHERE id='%s'", f["id"]))
		store, err := minio.New("127.0.0.1:"+setting("S3_PUBLISHED_PORT", "9000"), &minio.Options{Creds: credentials.NewStaticV4(env["S3_ACCESS_KEY"], env["S3_SECRET_KEY"], ""), Secure: false})
		must(err)
		objects := func() int {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			count := 0
			for object := range store.ListObjects(ctx, "careeria-files", minio.ListObjectsOptions{Prefix: key, Recursive: true, WithVersions: true}) {
				must(object.Err)
				count++
			}
			return count
		}
		scenarioAssert(objects() > 0, "исходный S3 объект отсутствует")
		scenarioRPC(bindings, "ReleaseBinding", object{"file_id": f["id"], "binding_id": b["id"], "operation_id": uuid.NewString(), "expected_file_version": f["version"], "expected_binding_version": b["version"]}, actor)
		deleted := false
		for n := 0; n < 90; n++ {
			state := scenarioSQL("file", fmt.Sprintf("SELECT state FROM public.files WHERE id='%s'", f["id"]))
			if state == "DELETED" {
				deleted = true
				break
			}
			time.Sleep(time.Second)
		}
		scenarioAssert(deleted, "File cleanup did not reach DELETED after write horizon")
		scenarioAssert(objects() == 0, "S3 версии остались после DELETED")
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		pending := 0
		for part := range store.ListIncompleteUploads(ctx, "careeria-files", key, true) {
			must(part.Err)
			pending++
		}
		scenarioAssert(pending == 0, "незавершённый multipart остался после DELETED")
	})
	if s.Status != "PASS" {
		panic("physical File cleanup scenario failed")
	}
}
