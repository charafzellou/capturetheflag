package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func post(h http.HandlerFunc, body string) string {
	w := httptest.NewRecorder()
	h(w, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)))
	return w.Body.String()
}

func authBody(name string) string {
	return fmt.Sprintf(`{"User":%q,"Secret":%q}`, name, usersSecrets[name])
}

func TestPlayersProgressIndependently(t *testing.T) {
	post(handlerSignup, `{"User":"alice"}`)
	post(handlerSignup, `{"User":"bobby"}`)
	before := post(handlerLevel, authBody("alice"))

	post(handlerCheck, `{"User":"bobby"}`)
	post(handlerUserPoints, authBody("bobby"))

	if after := post(handlerLevel, authBody("alice")); after != before {
		t.Errorf("another player changed alice's level: %q then %q", before, after)
	}
}

func TestSigningUpAgainKeepsPoints(t *testing.T) {
	post(handlerSignup, `{"User":"carol"}`)
	usersPoints["carol"] = 42
	post(handlerSignup, `{"User":"carol"}`)

	if usersPoints["carol"] != 42 {
		t.Errorf("points = %d, want 42", usersPoints["carol"])
	}
}

func TestEveryHintIsReachable(t *testing.T) {
	post(handlerSignup, `{"User":"dave1"}`)
	body := authBody("dave1")

	seen := map[string]bool{}
	for i := 0; i < 600; i++ {
		seen[post(getHint, body)] = true
	}
	if len(seen) != 7 {
		t.Errorf("got %d different hints, want 7", len(seen))
	}
}
