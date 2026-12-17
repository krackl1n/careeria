package main

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/google/uuid"
)

func scenarioSQLCommand(database, query string) (string, error) {
	command := exec.Command("docker", "compose", "-f", "docker-compose.local.yaml", "exec", "-T", "postgres", "psql", "-At", "-v", "ON_ERROR_STOP=1", "-U", setting("POSTGRES_USER", "careeria"), "-d", database)
	command.Stdin = strings.NewReader(query)
	raw, err := command.CombinedOutput()
	return string(raw), err
}
func scenarioIdentityFixture() string {
	id := uuid.NewString()
	scenarioSQL("identity", fmt.Sprintf("INSERT INTO public.identities(id,status,created_at,updated_at) VALUES ('%s','active',now(),now())", id))
	return id
}
func scenarioFileActor(name string) string {
	var values map[string]string
	must(json.Unmarshal([]byte(env["SERVICE_IDENTITIES"]), &values))
	return values[name]
}

func auditFuture(hours int) string {
	return time.Now().Add(time.Duration(hours) * time.Hour).UTC().Format(time.RFC3339)
}
