package main

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"github.com/tetratelabs/wazero/api"
	"go/parser"
	"go/token"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing/fstest"
	"time"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/runner/admin/v1"
	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"
)

type testCase struct {
	Input  string `json:"input"`
	Output string `json:"output"`
}

const limit = 1 << 20

var invalid = errors.New("invalid test suite")

func decodeCases(raw []byte) ([]testCase, error) {
	archive, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil || len(archive.File) != 1 || archive.File[0].Name != "cases.json" || archive.File[0].UncompressedSize64 > limit {
		return nil, invalid
	}
	f, err := archive.File[0].Open()
	if err != nil {
		return nil, invalid
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	var rows []struct{ Input, Output *string }
	if err != nil || len(data) > limit || json.Unmarshal(data, &rows) != nil || len(rows) == 0 || len(rows) > 64 {
		return nil, invalid
	}
	cases := make([]testCase, len(rows))
	for i, row := range rows {
		if row.Input == nil || row.Output == nil {
			return nil, invalid
		}
		cases[i] = testCase{Input: *row.Input, Output: *row.Output}
	}
	return cases, nil
}
func fetchCases(ctx context.Context, suite *pb.TestSuite, origin string) ([]testCase, error) {
	if suite == nil || !suite.ExpiresAt.AsTime().After(time.Now()) {
		return nil, invalid
	}
	u, err := url.Parse(suite.DownloadUrl)
	if err != nil || u.User != nil || u.Scheme+"://"+u.Host != origin || !u.Query().Has("X-Amz-Signature") {
		return nil, invalid
	}
	// Keep the signed Host header, but always connect to internal object storage.
	host := u.Host
	u.Host = "seaweedfs:9000"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, invalid
	}
	req.Host = host
	client := http.Client{Timeout: 4 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Do(req)
	if err != nil {
		return nil, invalid
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return nil, invalid
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	digest := sha256.Sum256(data)
	if err != nil || len(data) > limit || !strings.EqualFold(hex.EncodeToString(digest[:]), suite.Sha256) {
		return nil, invalid
	}
	return decodeCases(data)
}

const libraries = " fmt bufio bytes strings strconv math math/big math/bits os io sort slices maps container/heap container/list unicode unicode/utf8 encoding/json regexp time errors context sync "

func validSource(src string) bool {
	if strings.Contains(src, "//go:") {
		return false
	}
	file, err := parser.ParseFile(token.NewFileSet(), "main.go", src, parser.ImportsOnly)
	if err != nil || file.Name.Name != "main" {
		return false
	}
	for _, imp := range file.Imports {
		name, err := strconv.Unquote(imp.Path.Value)
		if err != nil || name == "" || strings.ContainsAny(name, " \t\r\n") || !strings.Contains(libraries, " "+name+" ") {
			return false
		}
	}
	return true
}
func build(ctx context.Context, dir, src string) ([]byte, error) {
	if err := os.WriteFile(dir+"/main.go", []byte(src), 0600); err != nil {
		return nil, err
	}
	for _, args := range [][]string{{"compile", "-p", "main", "-importcfg", "/etc/importcfg", "-o", "main.a", "main.go"}, {"link", "-importcfg", "/etc/importcfg", "-s", "-w", "-o", "main.wasm", "main.a"}} {
		cmd := exec.CommandContext(ctx, "/usr/local/bin/"+args[0], args[1:]...)
		cmd.Dir = dir
		cmd.Env = []string{"GOOS=wasip1", "GOARCH=wasm", "GOROOT=/usr/local/go", "GOMAXPROCS=2", "GOMEMLIMIT=192MiB"}
		if err := cmd.Run(); err != nil {
			return nil, err
		}
	}
	return os.ReadFile(dir + "/main.wasm")
}

type boundedOutput struct {
	bytes.Buffer
	overflow bool
}

func (b *boundedOutput) Write(p []byte) (int, error) {
	if b.Len()+len(p) > limit {
		b.overflow = true
		return 0, io.ErrShortWrite
	}
	return b.Buffer.Write(p)
}
func execute(parent context.Context, language, src string, cases []testCase) (pb.ExecutionStatus, error) {
	if language == "go" && !validSource(src) {
		return pb.ExecutionStatus_EXECUTION_STATUS_COMPILATION_ERROR, nil
	}
	dir, err := os.MkdirTemp("", "submission-")
	if err != nil {
		return 0, err
	}
	defer os.RemoveAll(dir)
	// CPython boots its standard library in each fresh WASI instance.
	suiteBudget := 6 * time.Second
	if language == "python" {
		suiteBudget = 10 * time.Second
	}
	ctx, cancel := context.WithTimeout(parent, suiteBudget)
	defer cancel()
	var wasm []byte
	switch language {
	case "go":
		wasm, err = build(ctx, dir, src)
	case "python":
		wasm, err = os.ReadFile("/opt/runtime/python-3.11.3.wasm")
	case "javascript":
		wasm, err = os.ReadFile("/opt/runtime/wasmedge_quickjs.wasm")
	default:
		return 0, errors.New("unsupported language")
	}
	if ctx.Err() != nil {
		return pb.ExecutionStatus_EXECUTION_STATUS_TIMEOUT, nil
	}
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return pb.ExecutionStatus_EXECUTION_STATUS_COMPILATION_ERROR, nil
		}
		return 0, err
	}
	rt := wazero.NewRuntimeWithConfig(ctx, wazero.NewRuntimeConfigInterpreter().WithCloseOnContextDone(true).WithMemoryLimitPages(1024))
	defer rt.Close(context.Background())
	module, err := rt.CompileModule(ctx, wasm)
	if err != nil {
		return 0, err
	}
	host := rt.NewHostModuleBuilder("wasi_snapshot_preview1")
	wasi_snapshot_preview1.NewFunctionExporter().ExportFunctions(host)
	// WasmEdge QuickJS imports socket extensions even for console scripts.
	// Deny every socket call with WASI ENOSYS, including standard socket imports.
	for _, imp := range module.ImportedFunctions() {
		_, name, _ := imp.Import()
		if strings.HasPrefix(name, "sock_") {
			host.NewFunctionBuilder().WithGoFunction(api.GoFunc(func(_ context.Context, stack []uint64) { stack[0] = 52 }), imp.ParamTypes(), imp.ResultTypes()).Export(name)
		}
	}
	if _, err = host.Instantiate(ctx); err != nil {
		return 0, err
	}
	config := wazero.NewModuleConfig().WithName("")
	budget := time.Second
	switch language {
	case "python":
		budget = 2500 * time.Millisecond
		config = config.WithArgs("python", "-I", "-S", "-c", src).WithFSConfig(wazero.NewFSConfig().WithReadOnlyDirMount("/opt/runtime/usr", "/usr"))
	case "javascript":
		config = config.WithArgs("quickjs", "/main.js").WithFS(fstest.MapFS{"main.js": &fstest.MapFile{Data: []byte("import * as __io from 'std'; const readline=()=>__io.in.getline();\n" + src)}})
	}
	for _, tc := range cases {
		var out boundedOutput
		// Fresh WASI instance per case. Only interpreter resources are mounted.
		run, stop := context.WithTimeout(ctx, budget)
		instance, err := rt.InstantiateModule(run, module, config.WithStdin(strings.NewReader(tc.Input)).WithStdout(&out).WithStderr(&out))
		expired := run.Err() != nil
		stop()
		if instance != nil {
			instance.Close(ctx)
		}
		if expired {
			return pb.ExecutionStatus_EXECUTION_STATUS_TIMEOUT, nil
		}
		if err != nil || out.overflow || strings.TrimSpace(out.String()) != strings.TrimSpace(tc.Output) {
			return pb.ExecutionStatus_EXECUTION_STATUS_FAILED, nil
		}
	}
	return pb.ExecutionStatus_EXECUTION_STATUS_PASSED, nil
}
