package server

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/mp3cko/z407-remote-anywhere/internal/appwin"
)

// lampSpeaker switches to USB when told to, like the real speakers, but
// ignores the Bluetooth key.
type lampSpeaker struct{ *fakeSpeaker }

func (s lampSpeaker) InputUSB() error {
	s.set(true, "usb")
	return nil
}

func (s lampSpeaker) set(connected bool, input string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.connected, s.input = connected, input
}

// lampScript reports the lit input lamps and the keys marked as pressed
// several times a second, and clicks the key the test answers with. The
// page's 5 s wait between two looks at the status is cut short.
const lampScript = `<script>
(() => {
  const later = window.setTimeout;
  window.setTimeout = (f, ms, ...args) => later(f, ms === 5000 ? 300 : ms, ...args);
  const keys = (pick) => [...document.querySelectorAll('button[data-input]')]
    .filter(pick).map((b) => b.dataset.cmd.replace('input_', '')).join();
  addEventListener('load', async () => {
    for (;;) {
      const lit = keys((b) => b.parentElement.querySelector('.led').classList.contains('lit'));
      const pressed = keys((b) => b.getAttribute('aria-pressed') === 'true');
      try {
        const res = await fetch('/test/tick?' + new URLSearchParams({ lit, pressed }));
        const cmd = await res.text();
        if (cmd) document.querySelector('[data-cmd=' + cmd + ']').click();
      } catch { /* the test is over */ }
      await new Promise((done) => later(done, 40));
    }
  });
})();
</script>`

// TestInputLamps opens the remote's page in a real browser, without a window,
// and checks that the lamps above the input keys follow the speakers. The
// page is the same on every system, Android included. It runs where the app
// shows it in a Chromium-based browser: on Windows and Linux.
func TestInputLamps(t *testing.T) {
	if runtime.GOOS == "darwin" {
		t.Skip("the Mac app shows the page in WebKit, not in a browser")
	}
	browser, ok := appwin.Real(runtime.GOOS).FindBrowser()
	if !ok {
		if os.Getenv("CI") != "" {
			t.Fatal("no Chromium-based browser on the CI machine")
		}
		t.Skip("no Chromium-based browser installed")
	}

	sp := lampSpeaker{&fakeSpeaker{volume: 50}}
	var (
		mu           sync.Mutex
		lit, pressed = "page not loaded", ""
		click        string
		gone         bool // the app does not answer
	)
	remote := New(sp, quiet)
	page := bytes.Replace(indexHTML, []byte("<head>"), []byte("<head>"+lampScript), 1)
	if len(page) == len(indexHTML) {
		t.Fatal("index.html has no <head> to put the script in")
	}
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		switch r.URL.Path {
		case "/":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write(page)
		case "/test/tick":
			lit, pressed = r.FormValue("lit"), r.FormValue("pressed")
			_, _ = w.Write([]byte(click))
			click = ""
		case "/api/events", "/sw.js": // not needed here
			http.NotFound(w, r)
		default:
			if gone {
				panic(http.ErrAbortHandler)
			}
			remote.ServeHTTP(w, r)
		}
	}))

	profile, err := os.MkdirTemp("", "z407-lamps")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	args := []string{"--headless=new", "--disable-gpu", "--no-first-run", "--no-default-browser-check",
		"--disable-extensions", "--disable-background-networking", "--user-data-dir=" + profile}
	if os.Getenv("CI") != "" && runtime.GOOS == "linux" {
		args = append(args, "--no-sandbox") // the CI machine may not allow the sandbox
	}
	var out bytes.Buffer
	cmd := exec.CommandContext(ctx, browser, append(args, ts.URL)...)
	cmd.Stdout, cmd.Stderr = &out, &out
	cmd.WaitDelay = 2 * time.Second
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		cancel()
		_ = cmd.Wait() // killed
		ts.CloseClientConnections()
		ts.Close()
		// The browser's other processes may hold its files a moment longer.
		for i := 0; i < 20 && os.RemoveAll(profile) != nil; i++ {
			time.Sleep(100 * time.Millisecond)
		}
	}()

	press := func(cmd string) {
		mu.Lock()
		defer mu.Unlock()
		click = cmd
	}
	wait := func(what, want string, limit time.Duration) {
		t.Helper()
		deadline := time.Now().Add(limit)
		for {
			mu.Lock()
			l, p := lit, pressed
			mu.Unlock()
			if l == want && p == want {
				return
			}
			if time.Now().After(deadline) {
				cancel()
				_ = cmd.Wait()
				t.Fatalf("%s: lit %q, pressed %q, want %q\nbrowser: %s", what, l, p, want, out.String())
			}
			time.Sleep(10 * time.Millisecond)
		}
	}

	const soon = 10 * time.Second
	// The first start of a browser on a fresh CI machine takes up to 40 s.
	wait("not connected", "", 2*time.Minute)
	sp.set(true, "aux")
	wait("connected, on AUX", "aux", soon)
	press("input_usb")
	wait("USB pressed", "usb", soon)
	press("input_bluetooth")
	wait("BT pressed: lit at once", "bluetooth", soon)
	wait("BT pressed, but the speakers stay on USB", "usb", soon)
	sp.set(true, "bluetooth")
	wait("switched elsewhere", "bluetooth", soon)
	sp.set(false, "")
	wait("connection lost", "", soon)
	sp.set(true, "aux")
	wait("connected again", "aux", soon)
	mu.Lock()
	gone = true
	mu.Unlock()
	wait("the app does not answer", "", soon)
}
