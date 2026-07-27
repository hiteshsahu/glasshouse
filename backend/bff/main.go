// Command bff is the chat backend-for-frontend. It sits between the React UI
// and the Inference Gateway: accepts an OpenAI-compatible chat request, attaches
// routing metadata (model, priority), forwards to the gateway, and streams the
// SSE response straight back. It does no model work itself — the point is to
// keep the UI thin and give the gateway/EPP a clean OpenAI surface to route on.
//
// API docs are generated from the annotations below, not hand-maintained —
// run `make docs` (swaggo/swag) after changing a route or its annotations,
// which regenerates docs/swagger.yaml. See docs.html + /docs.
//
// @title           Glasshouse Chat BFF
// @version         1.0
// @description     Thin proxy between the UI and the Inference Gateway. Does no model work itself.
// @host            localhost:8080
// @BasePath        /
package main

import (
	_ "embed"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

//go:embed docs/swagger.yaml
var openapiSpec []byte

//go:embed docs.html
var docsHTML []byte

// ChatCompletionMessage is one OpenAI-style chat message. Doc-only — the
// handler forwards the raw request body unmodified and never unmarshals it.
type ChatCompletionMessage struct {
	Role    string `json:"role" enums:"system,user,assistant"`
	Content string `json:"content"`
}

// ChatCompletionRequest is the OpenAI-compatible request forwarded upstream
// as-is. Doc-only, see ChatCompletionMessage.
type ChatCompletionRequest struct {
	Model    string                  `json:"model" example:"glasshouse"`
	Stream   bool                    `json:"stream"`
	Messages []ChatCompletionMessage `json:"messages"`
}

func main() {
	upstream := env("GLASSHOUSE_UPSTREAM", "http://inference-gateway.glasshouse.svc/v1/chat/completions")
	addr := env("GLASSHOUSE_ADDR", ":8080")

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", healthzHandler)
	mux.HandleFunc("/v1/chat/completions", proxy(upstream))
	mux.HandleFunc("/openapi.yaml", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/yaml")
		_, _ = w.Write(openapiSpec)
	})
	mux.HandleFunc("/docs", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(docsHTML)
	})

	log.Printf("bff listening on %s -> %s", addr, upstream)
	log.Fatal((&http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}).ListenAndServe())
}

// healthzHandler godoc
// @Summary  Liveness check
// @Tags     health
// @Produce  plain
// @Success  200  {string}  string  "ok"
// @Router   /healthz [get]
func healthzHandler(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, "ok") }

// proxy godoc
// @Summary      OpenAI-compatible chat completion, proxied and streamed
// @Description  Forwards the request body as-is to GLASSHOUSE_UPSTREAM, tagging it with
// @Description  X-Glasshouse-Priority (default "standard") and X-Glasshouse-Source: bff.
// @Description  The upstream status code and SSE body are streamed back unbuffered.
// @Tags         chat
// @Accept       json
// @Produce      text/event-stream
// @Param        X-Glasshouse-Priority  header  string                 false  "Routing priority hint"  default(standard)
// @Param        request                body    ChatCompletionRequest  true   "Chat completion request"
// @Success      200  {string}  string  "text/event-stream, proxied verbatim from upstream"
// @Failure      405  {string}  string  "method not allowed"
// @Failure      502  {string}  string  "bad gateway"
// @Router       /v1/chat/completions [post]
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
