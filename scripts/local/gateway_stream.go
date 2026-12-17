package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
)

func openStream(route httpRoute) (*http.Response, *bufio.Reader) {
	request, err := requestFor(route, object{}, token(fixture["peer"], ""))
	must(err)
	response, err := (&http.Client{Timeout: 40 * time.Second}).Do(request)
	must(err)
	record(route, "stream_connect", []int{200}, response.StatusCode, object{})
	reader := bufio.NewReader(response.Body)
	if response.StatusCode == 200 {
		line, err := reader.ReadBytes('\n')
		must(err)
		var message object
		must(json.Unmarshal(line, &message))
		if text(field(message, "result"), "kind") != "INBOX_SIGNAL_KIND_READY" {
			panic("stream did not produce READY")
		}
	}
	return response, reader
}
func streamCases() {
	route := methodRoute("careeria.notification.v1.NotificationService", "ConnectStream")
	first, reader := openStream(route)
	defer first.Body.Close()
	second, _ := openStream(route)
	defer second.Body.Close()
	checkHTTP(route, "stream_connection_limit", object{}, token(fixture["peer"], ""), []int{503}, nil)
	must(second.Body.Close())
	time.Sleep(250 * time.Millisecond)
	replacement, _ := openStream(route)
	must(replacement.Body.Close())
	time.Sleep(12 * time.Second)
	rpc("careeria.notification.v1.NotificationService", "ScheduleNotification", object{"create_request_id": uuid.NewString(), "recipient_id": fixture["peer"], "template_revision_id": fixture["revision"], "scheduled_at": time.Now().UTC().Format(time.RFC3339)}, fixture["owner"])
	line, err := reader.ReadBytes('\n')
	if err != nil {
		record(route, "stream_survives_http_write_timeout", []int{200}, 0, object{"error": object{"code": "connection closed before notification frame"}})
	} else {
		var signal object
		must(json.Unmarshal(line, &signal))
		actual := 200
		if text(field(signal, "result"), "kind") != "INBOX_SIGNAL_KIND_NOTIFICATION_AVAILABLE" {
			actual = 0
		}
		record(route, "stream_survives_http_write_timeout", []int{200}, actual, object{})
	}
	must(first.Body.Close())
	time.Sleep(250 * time.Millisecond)
	reopened, _ := openStream(route)
	must(reopened.Body.Close())
	fmt.Println("Checked stream connection limit, cancellation, reconnection and idle connection lifetime")
}
