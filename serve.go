package main

import (
	"bytes"
	"fmt"
	"net/http"
	"os"
	"strings"
	"sync"
)

const liveReloadPath = "/__livereload"

const liveReloadScript = `<script>
(function () {
  var es = new EventSource("` + liveReloadPath + `");
  es.addEventListener("reload", function () { location.reload(); });
})();
</script>`

// broadcasts reload events to connected browsers (via server-sent events).
type Reloader struct {
	mu      sync.Mutex
	clients map[chan struct{}]struct{}
}

func NewReloader() *Reloader {
	return &Reloader{clients: map[chan struct{}]struct{}{}}
}

// tells every connected browser to reload.
func (r *Reloader) Trigger() {
	r.mu.Lock()
	defer r.mu.Unlock()
	for c := range r.clients {
		select {
		case c <- struct{}{}:
		default: // already has a pending reload
		}
	}
}

func (r *Reloader) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(http.StatusOK)
	flusher.Flush()

	c := make(chan struct{}, 1)
	r.mu.Lock()
	r.clients[c] = struct{}{}
	r.mu.Unlock()

	defer func() {
		r.mu.Lock()
		delete(r.clients, c)
		r.mu.Unlock()
	}()

	for {
		select {
		case <-c:
			fmt.Fprint(w, "event: reload\ndata: now\n\n")
			flusher.Flush()
		case <-req.Context().Done():
			return
		}
	}
}

// buffers HTML responses so the live reload script can be added.
type htmlInjector struct {
	http.ResponseWriter
	buf    bytes.Buffer
	status int
}

func (h *htmlInjector) WriteHeader(code int) { h.status = code }
func (h *htmlInjector) Write(b []byte) (int, error) {
	return h.buf.Write(b)
}

func injectLiveReload(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Range/conditional requests would break buffering; the browser always gets fresh pages.
		r.Header.Del("Range")
		r.Header.Del("If-Modified-Since")
		r.Header.Del("If-None-Match")

		p := r.URL.Path
		if !(strings.HasSuffix(p, "/") || strings.HasSuffix(p, ".html")) {
			next.ServeHTTP(w, r)
			return
		}

		rec := &htmlInjector{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)

		body := rec.buf.Bytes()
		if strings.HasPrefix(w.Header().Get("Content-Type"), "text/html") {
			if i := bytes.LastIndex(bytes.ToLower(body), []byte("</body>")); i >= 0 {
				body = append(append(append([]byte{}, body[:i]...), liveReloadScript...), body[i:]...)
			} else {
				body = append(body, liveReloadScript...)
			}
			w.Header().Del("Content-Length")
		}
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(rec.status)
		w.Write(body)
	})
}

// serves a folder at localhost (or HOST, e.g. 0.0.0.0 inside Docker).
// if reload is non-nil, pages get a live reload script.
func Serve(root string, port uint, reload *Reloader, env EnvVars) error {
	host := os.Getenv("HOST")
	if host == "" {
		host = "127.0.0.1"
	}
	mux := http.NewServeMux()
	var files http.Handler = http.FileServer(http.Dir(root))
	if reload != nil {
		mux.Handle(liveReloadPath, reload)
		files = injectLiveReload(files)
	}
	mux.Handle("/", files)
	mux.HandleFunc("/status.txt", func(w http.ResponseWriter, r *http.Request) {
		StatusHandler(w, r, env)
	})
	return http.ListenAndServe(fmt.Sprintf("%s:%v", host, port), mux)
}
