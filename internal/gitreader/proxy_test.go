package gitreader

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestProxyAddress(t *testing.T) {
	for _, address := range []string{"http://127.0.0.1:7890", "https://example.org:443", "socks5://[::1]:1080", "socks5h://localhost:1080"} {
		if err := validateProxy(address); err != nil {
			t.Errorf("%s: %v", address, err)
		}
	}
	for _, address := range []string{"localhost:7890", "http://:80", "http://localhost:0", "http://localhost:65536", "http://user:pass@localhost:80", "ftp://localhost:80", "http://localhost:80/path"} {
		if validateProxy(address) == nil {
			t.Errorf("accepted %s", address)
		}
	}
	for _, target := range []string{"git@example.org:org/repo", "ssh://git@example.org/repo", "/tmp/repo"} {
		env, args, err := proxyOptions(target, "origin", "http://localhost:7890")
		if err != nil || env != nil || args != nil {
			t.Errorf("proxy applied to %s", target)
		}
	}
}

func TestPushViaManualProxy(t *testing.T) {
	dir, run, _ := pushRepo(t)
	seen := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		select {
		case seen <- req.Method + " " + req.Host:
		default:
		}
		w.WriteHeader(http.StatusForbidden)
	}))
	defer server.Close()
	t.Setenv("NO_PROXY", "*")
	run("remote", "set-url", "--push", "origin", "https://example.invalid/repo.git")
	run("config", "remote.origin.proxy", "http://127.0.0.1:1")
	run("commit", "--allow-empty", "-m", "test")
	if err := (&Reader{}).Push(dir, status(t, dir), server.URL); err == nil {
		t.Fatal("expected proxy rejection")
	}
	select {
	case request := <-seen:
		if request != "CONNECT example.invalid:443" {
			t.Fatal(request)
		}
	default:
		t.Fatal("proxy did not receive the request")
	}
	if run("config", "remote.origin.proxy") != "http://127.0.0.1:1" {
		t.Fatal("repository proxy changed")
	}
}
