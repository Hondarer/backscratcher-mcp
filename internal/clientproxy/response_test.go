package clientproxy

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// A destination may answer before it has read the whole request body. The proxy keeps forwarding
// the body while the response is copied, so the client can send the rest after reading part of it.
func TestFullDuplexPlainHTTP(t *testing.T) {
	head := bytes.Repeat([]byte{1}, 64<<10)
	rest := bytes.Repeat([]byte{2}, 512<<10)
	first := bytes.Repeat([]byte{3, 4, 5, 6}, 256<<10) // 1 MiB
	plain := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rc := http.NewResponseController(w)
		if err := rc.EnableFullDuplex(); err != nil {
			t.Error(err)
			return
		}
		b := make([]byte, len(head))
		if _, err := io.ReadFull(r.Body, b); err != nil || !bytes.Equal(b, head) {
			t.Errorf("first part of the request body: %v", err)
			return
		}
		w.Write(first)
		rc.Flush()
		b, err := io.ReadAll(r.Body)
		if err != nil || !bytes.Equal(b, rest) {
			t.Errorf("rest of the request body: %d, %v", len(b), err)
			return
		}
		w.Write([]byte("end"))
	}))
	defer plain.Close()
	target, _, _, _ := pair(t, []string{"127.0.0.1:*"})
	pr, pw := io.Pipe()
	defer pw.Close()
	// A failed relay must not leave the client writing the request body forever.
	stop := time.AfterFunc(10*time.Second, func() { pw.CloseWithError(errors.New("request body timed out")) })
	defer stop.Stop()
	go func() {
		if _, err := pw.Write(head); err != nil {
			pw.CloseWithError(err)
		}
	}()
	req, err := http.NewRequest("POST", plain.URL, pr)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := proxyClient(t, target).Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b := make([]byte, len(first))
	if _, err = io.ReadFull(resp.Body, b); err != nil || !bytes.Equal(b, first) {
		t.Fatalf("first part of the response: %v", err)
	}
	go func() {
		if _, err := pw.Write(rest); err != nil {
			return
		}
		pw.Close()
	}()
	b, err = io.ReadAll(resp.Body)
	if err != nil || string(b) != "end" {
		t.Fatalf("rest of the response: %q, %v", b, err)
	}
}

// rawDestination answers one request with response and closes the connection, returning its port.
func rawDestination(t *testing.T, response string) int {
	t.Helper()
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })
	go func() {
		c, err := listener.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		if _, err := http.ReadRequest(bufio.NewReader(c)); err != nil {
			return
		}
		io.WriteString(c, response)
	}()
	return listener.Addr().(*net.TCPAddr).Port
}

// readTruncated requests url through the proxy and fails the test unless the client sees an error,
// either for the request or while reading the body: a cut response must not look complete.
func readTruncated(t *testing.T, client *http.Client, url string, cut func()) {
	t.Helper()
	resp, err := client.Get(url)
	if err != nil {
		return
	}
	defer resp.Body.Close()
	if cut != nil {
		if _, err = io.ReadFull(resp.Body, make([]byte, 1)); err != nil {
			return
		}
		cut()
	}
	b, err := io.ReadAll(resp.Body)
	if err == nil {
		t.Fatalf("truncated response read without an error: %d bytes", len(b))
	}
}

func TestTruncatedChunkedResponse(t *testing.T) {
	port := rawDestination(t, "HTTP/1.1 200 OK\r\nTransfer-Encoding: chunked\r\n\r\n"+fmt.Sprintf("%x\r\n%s\r\n", 1000, bytes.Repeat([]byte("x"), 1000))+"400\r\npartial")
	target, _, _, _ := pair(t, []string{"127.0.0.1:*"})
	readTruncated(t, proxyClient(t, target), fmt.Sprintf("http://127.0.0.1:%d/", port), nil)
}

func TestTruncatedContentLengthResponse(t *testing.T) {
	port := rawDestination(t, "HTTP/1.1 200 OK\r\nContent-Length: 100000\r\n\r\n"+string(bytes.Repeat([]byte("x"), 50000)))
	target, _, _, _ := pair(t, []string{"127.0.0.1:*"})
	readTruncated(t, proxyClient(t, target), fmt.Sprintf("http://127.0.0.1:%d/", port), nil)
}

func TestResponseCutByChannelClose(t *testing.T) {
	release := make(chan struct{})
	plain := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write(bytes.Repeat([]byte("x"), 1000))
		http.NewResponseController(w).Flush()
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	defer plain.Close()
	defer close(release)
	target, _, _, bridge := pair(t, []string{"127.0.0.1:*"})
	readTruncated(t, proxyClient(t, target), plain.URL, func() { bridge.Close() })
}
