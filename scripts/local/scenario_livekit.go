package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"time"

	jwt "github.com/golang-jwt/jwt/v5"
)

func scenarioLiveKitRoomExists(room string) bool {
	now := time.Now()
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"iss": env["LIVEKIT_API_KEY"], "exp": now.Add(time.Minute).Unix(), "nbf": now.Add(-time.Second).Unix(), "video": object{"roomList": true}}).SignedString([]byte(env["LIVEKIT_API_SECRET"]))
	must(err)
	raw, err := json.Marshal(object{"names": []string{room}})
	must(err)
	request, err := http.NewRequest(http.MethodPost, "http://127.0.0.1:"+setting("LIVEKIT_HTTP_PUBLISHED_PORT", "7880")+"/twirp/livekit.RoomService/ListRooms", bytes.NewReader(raw))
	must(err)
	request.Header.Set("Authorization", "Bearer "+token)
	request.Header.Set("Content-Type", "application/json")
	response, err := httpClient.Do(request)
	must(err)
	defer response.Body.Close()
	scenarioAssert(response.StatusCode == 200, "LiveKit ListRooms failed")
	body, err := io.ReadAll(io.LimitReader(response.Body, 65536))
	must(err)
	var result object
	must(json.Unmarshal(body, &result))
	return len(scenarioArray(result, "rooms")) > 0
}

func scenarioLiveKitToken(value, room, actor string) {
	parsed, err := jwt.Parse(value, func(*jwt.Token) (any, error) { return []byte(env["LIVEKIT_API_SECRET"]), nil }, jwt.WithValidMethods([]string{"HS256"}), jwt.WithIssuer(env["LIVEKIT_API_KEY"]), jwt.WithSubject(actor), jwt.WithExpirationRequired())
	scenarioAssert(err == nil && parsed != nil && parsed.Valid, "LiveKit participant token is invalid")
	grants := parsed.Claims.(jwt.MapClaims)["video"].(map[string]any)
	scenarioAssert(grants["room"] == room && grants["roomJoin"] == true && grants["roomAdmin"] == nil && grants["roomCreate"] == nil, "LiveKit participant grant is inconsistent")
}
