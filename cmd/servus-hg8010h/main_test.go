package main

import (
	"bufio"
	"errors"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/DictumMortuum/servus-extapi/pkg/model"
)

// fakeONT serves a single telnet session and reports the lines it received.
// The session ends when the client sends exit.
func fakeONT(t *testing.T, exit string, hangOn string) (string, <-chan []string) {
	t.Helper()

	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })

	replies := map[string]string{
		"display onu info":       "status:O5\r\n",
		"display optic":          "RxPower   : -26.38 (dBm)\r\nTxPower   :  2.25 (dBm)\r\n",
		"display pon statistics": "Dropped packets : 7\r\nBip err : 3\r\nRx omci overflow : 2\r\nRx oversize : 1\r\n",
	}

	done := make(chan []string, 1)
	go func() {
		var lines []string
		defer func() { done <- lines }()

		c, err := l.Accept()
		if err != nil {
			return
		}
		defer c.Close()

		r := bufio.NewReader(c)
		read := func() (string, bool) {
			s, err := r.ReadString('\n')
			if err != nil {
				return "", false
			}
			s = strings.TrimSpace(s)
			lines = append(lines, s)
			return s, true
		}

		for _, p := range []string{"Login:", "Password:"} {
			c.Write([]byte(p))
			if _, ok := read(); !ok {
				return
			}
		}

		for {
			c.Write([]byte("\r\nWAP>"))
			s, ok := read()
			if !ok || s == exit || s == hangOn {
				return
			}
			c.Write([]byte(s + "\r\n" + replies[s]))
		}
	}()

	return l.Addr().String(), done
}

func session(t *testing.T, done <-chan []string) string {
	t.Helper()
	select {
	case lines := <-done:
		return strings.Join(lines, "|")
	case <-time.After(10 * time.Second):
		t.Fatal("the session did not end")
		return ""
	}
}

func TestParseStatsLogsOut(t *testing.T) {
	const commands = "user|secret|display onu info|display optic|display pon statistics"

	for exit, want := range map[string]string{
		"quit":   commands + "|quit",
		"logout": commands + "|quit|logout",
	} {
		t.Run(exit, func(t *testing.T) {
			addr, done := fakeONT(t, exit, "")

			got, err := parseStats(addr, "user", "secret")
			if err != nil {
				t.Fatal(err)
			}

			expected := model.Ont{Status: true, RxPower: -26.38, TxPower: 2.25, DroppedPackets: 7, BIPErrors: 3, RxOMCIOverflow: 2, RxOversize: 1}
			if *got != expected {
				t.Errorf("got %+v, want %+v", *got, expected)
			}
			if s := session(t, done); s != want {
				t.Errorf("session was %q, want %q", s, want)
			}
		})
	}
}

func TestParseStatsReportsDroppedSession(t *testing.T) {
	addr, _ := fakeONT(t, "quit", "display optic")
	if _, err := parseStats(addr, "user", "secret"); err == nil {
		t.Fatal("expected an error")
	}
}

func TestPoller(t *testing.T) {
	var err error
	calls := 0
	p := newPoller(func() (*model.Ont, error) {
		calls++
		if err != nil {
			return nil, err
		}
		return &model.Ont{Host: "ont", RxPower: -26}, nil
	})

	if _, e := p.metrics(); e == nil {
		t.Error("expected an error before the first read")
	}

	if d := p.poll(); d != 5*time.Minute {
		t.Errorf("waited %s after a successful read", d)
	}
	for range 10 {
		if m, e := p.metrics(); e != nil || len(m) == 0 {
			t.Fatalf("got %v, %v", m, e)
		}
	}
	if calls != 1 {
		t.Errorf("scrapes caused %d reads, want 1", calls)
	}

	err = errors.New("timeout")
	for i, want := range []time.Duration{5, 10, 15, 15} {
		if d := p.poll(); d != want*time.Minute {
			t.Errorf("failure %d: waited %s, want %s", i+1, d, want*time.Minute)
		}
	}
	if _, e := p.metrics(); e == nil {
		t.Error("a failed read must not serve the old reading")
	}

	err = nil
	if d := p.poll(); d != 5*time.Minute {
		t.Errorf("waited %s after recovering", d)
	}
	if _, e := p.metrics(); e != nil {
		t.Error(e)
	}
}
