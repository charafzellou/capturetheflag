package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"
)

func TestParallelPlayers(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/ping", handlerPing)
	mux.HandleFunc("/signup", handlerSignup)
	mux.HandleFunc("/check", handlerCheck)
	srv := httptest.NewServer(serialize(mux))
	defer srv.Close()

	var wg sync.WaitGroup
	for i := 0; i < 30; i++ {
		wg.Add(1)
		go func(name string) {
			defer wg.Done()
			for _, path := range []string{"/signup", "/check", "/ping"} {
				method := http.MethodPost
				if path == "/ping" {
					method = http.MethodGet
				}
				req, err := http.NewRequest(method, srv.URL+path, strings.NewReader(`{"User":"`+name+`"}`))
				if err != nil {
					t.Error(err)
					return
				}
				res, err := http.DefaultClient.Do(req)
				if err != nil {
					t.Error(err)
					return
				}
				io.Copy(io.Discard, res.Body)
				res.Body.Close()
				if res.StatusCode != http.StatusOK {
					t.Errorf("%s: status %d", path, res.StatusCode)
				}
			}
		}(fmt.Sprintf("player%d", i))
	}
	wg.Wait()
}

func childTest(t *testing.T, name, dir, env string) *exec.Cmd {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(exe, "-test.run=^"+name+"$")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env)
	return cmd
}

func TestLogFilesWithoutLogDirectory(t *testing.T) {
	if os.Getenv("CTF_LOG_CHILD") == "1" {
		writeLogFile("api\n")
		writeResultFile("result\n")
		return
	}
	// The writers exit the process on error, so run them in a child process.
	dir := t.TempDir()
	cmd := childTest(t, "TestLogFilesWithoutLogDirectory", dir, "CTF_LOG_CHILD=1")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("writing logs in an empty directory: %v\n%s", err, out)
	}
}
