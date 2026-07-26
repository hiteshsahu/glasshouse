// Command bff is the chat backend-for-frontend. It sits between the React UI
// and the Inference Gateway: accepts an OpenAI-compatible chat request, attaches
// routing metadata (model, priority), forwards to the gateway, and streams the
// SSE response straight back. It does no model work itself — the point is to
// keep the UI thin and give the gateway/EPP a clean OpenAI surface to route on.
package main

import (
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	upstream := env("GLASSHOUSE_UPSTREAM", "http://inference-gateway.glasshouse.svc/v1/chat/completions")
	addr := env("GLASSHOUSE_ADDR", ":8080")

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, "ok") })
	mux.HandleFunc("/v1/chat/completions", proxy(upstream))

	log.Printf("bff listening on %s -> %s", addr, upstream)
	log.Fatal((&http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}).ListenAndServe())
}

func proxy(upstream string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		out, err := http.NewRequestWithContext(r.Context(), http.MethodPost, upstream, r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		out.Header.Set("Content-Type", "application/json")
		// Routing metadata the EPP / gateway can key on.
		out.Header.Set("X-Glasshouse-Priority", header(r, "X-Glasshouse-Priority", "standard"))
		out.Header.Set("X-Glasshouse-Source", "bff")

		resp, err := http.DefaultClient.Do(out)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()

		// Stream SSE through unbuffered so first-token latency is preserved.
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.WriteHeader(resp.StatusCode)
		fl, _ := w.(http.Flusher)
		buf := make([]byte, 4096)
		for {
			n, err := resp.Body.Read(buf)
			if n > 0 {
				_, _ = w.Write(buf[:n])
				if fl != nil {
					fl.Flush()
				}
			}
			if err != nil {
				return
			}
		}
	}
}

func header(r *http.Request, k, def string) string {
	if v := r.Header.Get(k); v != "" {
		return v
	}
	return def
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
