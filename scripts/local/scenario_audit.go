package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/types/dynamicpb"
)

type scenarioResult struct {
	Service string      `json:"service"`
	ID      string      `json:"id"`
	Title   string      `json:"title"`
	Source  string      `json:"source"`
	Line    int         `json:"line"`
	Status  string      `json:"status"`
	Note    string      `json:"note"`
	Checks  []resultRow `json:"checks,omitempty"`
}

var scenarios []*scenarioResult
var activeScenario string
var scenarioData = object{}
var scenarioCode = regexp.MustCompile(`^[A-Z][0-9][0-9] `)

func scenarioInventory() {
	for _, service := range []string{"identity", "candidate", "company", "vacancy", "hiring", "notification", "file", "communication"} {
		path := filepath.Join("docs/services", service, "use-cases.md")
		raw, err := os.ReadFile(path)
		must(err)
		identityIndex := 0
		for n, line := range strings.Split(string(raw), "\n") {
			if !strings.HasPrefix(line, "| ") {
				continue
			}
			cells := strings.Split(line, "|")
			title := strings.ReplaceAll(strings.TrimSpace(cells[1]), "**", "")
			id := ""
			if scenarioCode.MatchString(title) {
				id = title[:3]
			} else if service == "identity" && n >= 14 && title != "Сценарий" {
				identityIndex++
				id = fmt.Sprintf("ID%02d", identityIndex)
			}
			if id == "" {
				continue
			}
			scenarios = append(scenarios, &scenarioResult{Service: service, ID: id, Title: title, Source: path, Line: n + 1, Status: "NOT_CHECKED"})
		}
	}
}
func scenario(service, id string) *scenarioResult {
	for _, s := range scenarios {
		if s.Service == service && s.ID == id {
			return s
		}
	}
	panic("unknown documented scenario " + service + "/" + id)
}
func scenarioNote(service, id, state, note string) {
	s := scenario(service, id)
	s.Status = state
	s.Note = note
}
func scenarioCheck(service, id, note string, check func()) {
	s := scenario(service, id)
	activeScenario = service + "/" + id
	start := len(rows)
	if s.Status != "FAIL" {
		s.Status = "PASS"
	}
	if s.Note == "" {
		s.Note = note
	} else if s.Note != note {
		s.Note += "; " + note
	}
	defer func() {
		s.Checks = append(s.Checks, rows[start:]...)
		if failure := recover(); failure != nil {
			s.Status = "FAIL"
			s.Note += "; " + fmt.Sprint(failure)
		}
		for _, row := range s.Checks {
			if !row.Passed {
				s.Status = "FAIL"
			}
		}
		fmt.Printf("%s %s/%s %s\n", s.Status, service, id, s.Note)
		activeScenario = ""
	}()
	check()
}
func scenarioAssert(value bool, note string) {
	if !value {
		panic(note)
	}
}
func scenarioRPC(service, method string, input object, actor string, expected ...int) object {
	if len(expected) == 0 {
		expected = []int{200}
	}
	route := methodRoute(service, method)
	bearer := ""
	if actor != "" {
		bearer = token(actor, "")
	}
	request, err := requestFor(route, input, bearer)
	must(err)
	actual, body, err := execute(request, route.Method.IsStreamingServer())
	must(err)
	record(route, "scenario:"+activeScenario, expected, actual, body)
	if !rows[len(rows)-1].Passed {
		panic(fmt.Sprintf("%s: expected %v, got %d (%s)", method, expected, actual, reason(body)))
	}
	time.Sleep(160 * time.Millisecond)
	if actual >= 200 && actual < 400 && !route.Method.IsStreamingServer() {
		message := dynamicpb.NewMessage(route.Method.Output())
		raw, _ := json.Marshal(body)
		if err := protojson.Unmarshal(raw, message); err == nil {
			encoded, err := (protojson.MarshalOptions{UseProtoNames: true}).Marshal(message)
			must(err)
			must(json.Unmarshal(encoded, &body))
		}
	}
	return body
}
func scenarioArray(value object, key string) []any { result, _ := value[key].([]any); return result }
func scenarioObject(value any) object {
	result, ok := value.(map[string]any)
	if !ok {
		panic("expected response object")
	}
	return result
}
func scenarioVersion(service, method, idKey, id, actor, responseKey string) any {
	return field(scenarioRPC(service, method, object{idKey: id}, actor), responseKey)["version"]
}
func scenarioSQL(database, query string) string {
	output, err := scenarioSQLCommand(database, query)
	if err != nil {
		panic(fmt.Errorf("scenario database observation: %w", err))
	}
	return strings.TrimSpace(output)
}
func scenarioReports() {
	_ = os.MkdirAll(".local", 0700)
	for _, s := range scenarios {
		if s.Status == "NOT_CHECKED" {
			s.Status = "BLOCKED"
			s.Note = "Scenario prerequisites did not complete; no successful business verification claimed"
		}
	}
	raw, err := json.MarshalIndent(scenarios, "", "  ")
	must(err)
	must(os.WriteFile(".local/scenario-audit.json", raw, 0600))
	raw, err = json.MarshalIndent(rows, "", "  ")
	must(err)
	must(os.WriteFile(".local/scenario-http-checks.json", raw, 0600))
	rawHTTP, err := os.Create(".local/scenario-http-checks.csv")
	must(err)
	httpCSV := csv.NewWriter(rawHTTP)
	must(httpCSV.Write([]string{"rpc", "method", "route", "case", "expected_http", "actual_http", "passed", "reason"}))
	for _, r := range rows {
		must(httpCSV.Write([]string{r.RPC, r.Verb, r.Path, r.Case, fmt.Sprint(r.Expected), fmt.Sprint(r.Actual), fmt.Sprint(r.Passed), r.Reason}))
	}
	httpCSV.Flush()
	must(httpCSV.Error())
	must(rawHTTP.Close())
	f, err := os.Create(".local/scenario-audit.csv")
	must(err)
	w := csv.NewWriter(f)
	must(w.Write([]string{"service", "scenario", "title", "status", "checks", "source", "note"}))
	totals := map[string]int{"FAIL": 0}
	var md strings.Builder
	md.WriteString("# Проверка документированных бизнес-сценариев\n\n")
	fmt.Fprintf(&md, "Сценариев: %d. Реальных HTTP-проверок: %d.\n\n", len(scenarios), len(rows))
	md.WriteString("Набор содержит штатные ветки и характерные отказы; это не исчерпывающий перебор всех гонок и комбинаций входных данных. При подтверждённых FAIL команда завершается кодом 1.\n\n")
	md.WriteString("API Gateway: публичные действия проходят HTTP -> gRPC; внутренние admin-вызовы Identity идут по gRPC, как предусмотрено контрактами. BFF и UI здесь не проверяются. Предыдущий протокольный отчёт: [gateway-exceptions.csv](gateway-exceptions.csv).\n\n")
	md.WriteString("Восемь существующих бизнес-сервисов; Integration, Assessment, федеративный вход и доработка уведомлений отложены по указанию пользователя. Проверка существующего IN_APP-контура Notification выполняется. API Gateway проверяется как транспорт всех публичных вызовов.\n\n")
	md.WriteString("Используются локальные тестовые identity, JWT dev-ключа и явно выданные fixture-права OpenFGA. Это не проверка автоматической проекции прав. OTP читается только из локального outbox для проверки обработчика; реальная доставка кода пользователю отмечается отдельно. Байты файлов идут напрямую в MinIO по подписанным URL. Секреты и временные URL в отчёт не записываются.\n\n")
	for _, s := range scenarios {
		totals[s.Status]++
	}
	keys := []string{}
	for k := range totals {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Fprintf(&md, "- %s: %d\n", k, totals[k])
	}
	md.WriteString("\n## Подтверждённые разрывы\n\n")
	if totals["FAIL"] == 0 {
		md.WriteString("В выполненном наборе расхождений не выявлено. Частичная реализация и неподключённые сценарии перечислены отдельно.\n")
	}

	for _, s := range scenarios {
		if s.Status == "FAIL" {
			fmt.Fprintf(&md, "- **%s / %s**: %s\n", s.Service, s.Title, strings.ReplaceAll(s.Note, "|", "/"))
		}
	}
	md.WriteString("\n## Не подключено или не реализовано\n\n")
	for _, s := range scenarios {
		if s.Status == "NOT_WIRED" || s.Status == "NOT_IMPLEMENTED" {
			fmt.Fprintf(&md, "- **%s / %s**: %s\n", s.Service, s.Title, s.Note)
		}
	}
	md.WriteString("\n## Что означают результаты\n\n")

	md.WriteString("\nPASS означает проверку описанного локального сценария; PARTIAL — подтверждена только часть; FAIL — наблюдаемое расхождение; NOT_WIRED — код не подключён к запуску; NOT_IMPLEMENTED — нет реализации/контракта; BLOCKED — отсутствует необходимая предпосылка; DEFERRED — сценарий зависит от отложенных Integration/Assessment.\n\n")
	for _, service := range []string{"identity", "candidate", "company", "vacancy", "hiring", "notification", "file", "communication"} {
		fmt.Fprintf(&md, "## %s\n\n| Сценарий | Статус | Проверок HTTP | Результат |\n|---|---|---:|---|\n", service)
		for _, s := range scenarios {
			if s.Service != service {
				continue
			}
			must(w.Write([]string{s.Service, s.ID, s.Title, s.Status, fmt.Sprint(len(s.Checks)), fmt.Sprintf("%s:%d", s.Source, s.Line), s.Note}))
			fmt.Fprintf(&md, "| [%s](../%s#L%d) | %s | %d | %s |\n", s.Title, s.Source, s.Line, s.Status, len(s.Checks), strings.ReplaceAll(s.Note, "|", "/"))
		}
		md.WriteByte('\n')
	}
	w.Flush()
	must(w.Error())
	must(f.Close())
	must(os.WriteFile(".local/scenario-audit.md", []byte(md.String()), 0600))
	fmt.Printf("SCENARIOS=%d HTTP_CHECKS=%d STATUS=%v\n", len(scenarios), len(rows), totals)
}
func runScenarioAudit() {
	initialize()
	scenarioInventory()
	defer scenarioReports()
	run()
	scenarioIdentity()
	scenarioCompany()
	scenarioCandidate()
	scenarioVacancy()
	scenarioHiring()
	scenarioFile()
	scenarioCommunication()
	scenarioNotification()
	for _, s := range scenarios {
		if s.Status == "FAIL" {
			panic("documented scenarios have confirmed failures; see .local/scenario-audit.md")
		}
	}
}
