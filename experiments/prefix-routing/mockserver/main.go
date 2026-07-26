// Command mockserver is a stand-in for a vLLM replica. It is NOT vLLM — it
// only models the one behavior the routing experiment measures: prefill is
// cheap when the prompt's prefix is already in this replica's KV cache, and
// expensive when it isn't. That lets the harness produce a real, labeled TTFT
// delta on a laptop. Real numbers come from real vLLM (--enable-prefix-caching).
package main

import (
	"container/list"
	"crypto/sha256"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"
)

type chatRequest struct {
	Model    string `json:"model"`
	Stream   bool   `json:"stream"`
	Messages []struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	} `json:"messages"`
}

func main() {
	addr := flag.String("addr", ":18001", "listen address")
	name := flag.String("name", "replica-a", "replica name (echoed in responses)")
	coldBaseMs := flag.Int("cold-base-ms", 40, "fixed prefill cost on a cache miss")
	perTokMs := flag.Float64("per-token-ms", 0.20, "added prefill cost per uncached prompt token")
	warmMs := flag.Int("warm-ms", 15, "prefill cost on a prefix-cache hit")
	itlMs := flag.Int("itl-ms", 8, "inter-token latency during decode")
	outTokens := flag.Int("out-tokens", 12, "tokens to emit per response")
	prefixTokens := flag.Int("prefix-tokens", 64, "how many leading tokens count as the cacheable prefix")
	cacheCap := flag.Int("cache-cap", 0, "max distinct prefixes held in KV cache (0 = unlimited)")
	flag.Parse()

	cache := newPrefixCache(*cacheCap)

	http.HandleFunc("/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		var req chatRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		prompt := joinMessages(req.Messages)
		toks := strings.Fields(prompt)
		prefix := toks
		if len(prefix) > *prefixTokens {
			prefix = prefix[:*prefixTokens]
		}
		key := hash(strings.Join(prefix, " "))

		// Model prefill: hit => warm, miss => cold + per-token, then cache the prefix.
		var prefill time.Duration
		if cache.hit(key) {
			prefill = time.Duration(*warmMs) * time.Millisecond
		} else {
			prefill = time.Duration(*coldBaseMs)*time.Millisecond +
				time.Duration(float64(len(toks))*(*perTokMs))*time.Millisecond
			cache.add(key)
		}
		time.Sleep(prefill) // this is what the harness measures as TTFT

		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("X-Glasshouse-Replica", *name)
		fl, _ := w.(http.Flusher)
		for i := 0; i < *outTokens; i++ {
			if i > 0 {
				time.Sleep(time.Duration(*itlMs) * time.Millisecond)
			}
			fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"content\":\"tok%d \"}}]}\n\n", i)
			if fl != nil {
				fl.Flush()
			}
		}
		fmt.Fprint(w, "data: [DONE]\n\n")
	})

	log.Printf("mock replica %q on %s (cold=%dms warm=%dms)", *name, *addr, *coldBaseMs, *warmMs)
	log.Fatal(http.ListenAndServe(*addr, nil))
}

// prefixCache is an LRU of cached prefixes, modeling finite KV-cache capacity
// in HBM. Under capacity pressure, a replica that sees too many distinct
// prefixes evicts and misses — which is exactly the cost KV-aware routing avoids.
type prefixCache struct {
	mu  sync.Mutex
	cap int
	ll  *list.List
	idx map[string]*list.Element
}

func newPrefixCache(cap int) *prefixCache {
	return &prefixCache{cap: cap, ll: list.New(), idx: map[string]*list.Element{}}
}

func (c *prefixCache) hit(k string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if el, ok := c.idx[k]; ok {
		c.ll.MoveToFront(el)
		return true
	}
	return false
}

func (c *prefixCache) add(k string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if el, ok := c.idx[k]; ok {
		c.ll.MoveToFront(el)
		return
	}
	c.idx[k] = c.ll.PushFront(k)
	if c.cap > 0 && c.ll.Len() > c.cap {
		tail := c.ll.Back()
		if tail != nil {
			c.ll.Remove(tail)
			delete(c.idx, tail.Value.(string))
		}
	}
}

func joinMessages(ms []struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}) string {
	var b strings.Builder
	for _, m := range ms {
		b.WriteString(m.Content)
		b.WriteByte(' ')
	}
	return b.String()
}

func hash(s string) string {
	h := sha256.Sum256([]byte(s))
	return fmt.Sprintf("%x", h[:8])
}
