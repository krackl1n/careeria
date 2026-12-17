package main

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"sync"
	"time"
)

func composeAction(action, service string) {
	output, err := exec.Command("docker", "compose", "-f", "docker-compose.local.yaml", action, service).CombinedOutput()
	if err != nil {
		panic(fmt.Errorf("compose %s %s: %w: %s", action, service, err, output))
	}
}

func outageCases() {
	routes := allRoutes()
	for _, service := range []string{"candidate", "company", "vacancy", "hiring", "file", "communication", "assessment", "notification"} {
		func() {
			action, restore := "pause", "unpause"
			if service == "notification" {
				action, restore = "stop", "start"
			}
			composeAction(action, service)
			defer composeAction(restore, service)
			bearer := token(fixture["owner"], "")
			if service == "file" {
				var identities map[string]string
				must(json.Unmarshal([]byte(env["SERVICE_IDENTITIES"]), &identities))
				bearer = token(identities["candidate"], "")
			}
			type outcome struct {
				route   httpRoute
				actual  int
				body    object
				failure error
			}
			outcomes := make(chan outcome, len(routes))
			slots := make(chan struct{}, 4)
			var workers sync.WaitGroup
			for _, route := range routes {
				if !strings.Contains(route.RPC, "."+service+".") {
					continue
				}
				input := generatedMessage(route.Method.Input(), 0)
				request, err := requestFor(route, input, bearer)
				must(err)
				workers.Add(1)
				slots <- struct{}{}
				go func() {
					defer workers.Done()
					defer func() { <-slots }()
					actual, body, err := execute(request, route.Method.IsStreamingServer())
					outcomes <- outcome{route, actual, body, err}
				}()
			}
			workers.Wait()
			close(outcomes)
			for outcome := range outcomes {
				if outcome.failure != nil {
					outcome.body = object{"error": object{"code": outcome.failure.Error()}}
				}
				record(outcome.route, "backend_unavailable", []int{503, 504}, outcome.actual, outcome.body)
				if !rows[len(rows)-1].Passed {
					fmt.Printf("FAIL %s backend_unavailable actual=%d reason=%s\n", outcome.route.RPC, outcome.actual, reason(outcome.body))
				}
			}
		}()
		fmt.Println("Checked backend outage:", service)
		time.Sleep(time.Second)
	}
}
