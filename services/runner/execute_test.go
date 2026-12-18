package main

import (
	"archive/zip"
	"bytes"
	"os"
	"testing"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/runner/admin/v1"
)

func TestCases(t *testing.T) {
	for _, s := range []struct {
		name, content string
		valid         bool
	}{
		{"cases.json", `[{"input":"1","output":"2"}]`, true},
		{"../cases.json", "[]", false},
		{"cases.json", "[]", false},
		{"cases.json", "not json", false},
		{"cases.json", "[null]", false},
		{"cases.json", `[{"input":""}]`, false},
		{"cases.json", `[{"output":null,"input":""}]`, false},
	} {
		var b bytes.Buffer
		archive := zip.NewWriter(&b)
		f, err := archive.Create(s.name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = f.Write([]byte(s.content)); err != nil {
			t.Fatal(err)
		}
		if err = archive.Close(); err != nil {
			t.Fatal(err)
		}
		_, err = decodeCases(b.Bytes())
		if (err == nil) != s.valid {
			t.Fatalf("%s: %v", s.name, err)
		}
	}
}
func TestSource(t *testing.T) {
	if !validSource("package main\nimport \"fmt\"\nfunc main(){fmt.Println(1)}") {
		t.Fatal("valid main rejected")
	}
	for _, s := range []string{"package lib", "package main\nimport \"unsafe\"", "package main\nimport \"net/http\"", "package main\n//go:embed secret"} {
		if validSource(s) {
			t.Fatal("unexpected acceptance")
		}
	}
}
func TestWASI(t *testing.T) {
	if os.Getenv("RUNNER_TEST_WASI") != "1" {
		t.Skip("requires runner image")
	}
	for _, tc := range []struct {
		name, src string
		want      pb.ExecutionStatus
	}{
		{"correct", `import "fmt";func main(){var x int;fmt.Scan(&x);fmt.Println(x+1)}`, pb.ExecutionStatus_EXECUTION_STATUS_PASSED},
		{"wrong", `func main(){println(42)}`, pb.ExecutionStatus_EXECUTION_STATUS_FAILED},
		{"syntax", `func main(){`, pb.ExecutionStatus_EXECUTION_STATUS_COMPILATION_ERROR},
		{"timeout", `func main(){for{}}`, pb.ExecutionStatus_EXECUTION_STATUS_TIMEOUT},
		{"isolation", `import "os";func main(){if _,err:=os.ReadFile("/etc/importcfg");err!=nil && len(os.Environ())==0{println(2)}}`, pb.ExecutionStatus_EXECUTION_STATUS_PASSED},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := execute(t.Context(), "go", "package main\n"+tc.src, []testCase{{"1", "2"}})
			if err != nil || got != tc.want {
				t.Fatalf("got %s, error %v", got, err)
			}
		})
	}
}

func TestInterpreters(t *testing.T) {
	if os.Getenv("RUNNER_TEST_WASI") != "1" {
		t.Skip("requires runner image")
	}
	for language, src := range map[string]string{"python": "print(sum(map(int,input().split())))", "javascript": "console.log(readline().split(' ').reduce((a,b)=>a+Number(b),0))"} {
		t.Run(language, func(t *testing.T) {
			got, err := execute(t.Context(), language, src, []testCase{{"1 2\n", "3"}, {"0 0\n", "0"}, {"125 63\n", "188"}})
			if err != nil || got != pb.ExecutionStatus_EXECUTION_STATUS_PASSED {
				t.Fatalf("%v %v", got, err)
			}
		})
	}
}

func TestInterpreterLimits(t *testing.T) {
	if os.Getenv("RUNNER_TEST_WASI") != "1" {
		t.Skip("requires runner image")
	}
	for _, tc := range []struct {
		name, language, src string
		want                pb.ExecutionStatus
	}{
		{"js-loop", "javascript", "while(true){}", pb.ExecutionStatus_EXECUTION_STATUS_TIMEOUT},
		{"python-stdlib", "python", "import os; print(int(not os.path.exists('/etc/importcfg') and not os.getenv('RUNNER_TOKEN')))", pb.ExecutionStatus_EXECUTION_STATUS_PASSED},
		{"wrong-output", "javascript", "console.log(42)", pb.ExecutionStatus_EXECUTION_STATUS_FAILED},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := execute(t.Context(), tc.language, tc.src, []testCase{{"", "1"}})
			if err != nil || got != tc.want {
				t.Fatalf("%v %v", got, err)
			}
		})
	}
}
