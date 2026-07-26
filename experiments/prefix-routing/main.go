// Command prefix-routing measures the one decision the repo is built around:
// routing a shared-prefix workload to the replica that already holds the prefix
// (KV-cache-aware, as the GIE Endpoint Picker does) versus spraying it
// round-robin. Same engine, same prompts — only the routing changes.
//
// Two modes:
//
//	local   : two mock replicas on two URLs; the harness does the routing so you
//	          can see the mechanism and the delta without a cluster or a GPU.
//	gateway : one Inference Gateway URL; the real EPP does the routing. Run the
//	          baseline against a plain round-robin Service on the same replicas.
//
// TTFT is time-to-first-token: wall time from request send to the first SSE
// delta carrying content.
package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"sort"
	"strings"
	"time"
)

func main() {
	mode := flag.String("mode", "local", "local | gateway")
	a := flag.String("a", "http://127.0.0.1:18001", "replica A base URL")
	b := flag.String("b", "http://127.0.0.1:18002", "replica B base URL")
	gw := flag.String("gateway", "", "gateway URL (mode=gateway)")
	n := flag.Int("n", 400, "total requests per strategy")
	sessions := flag.Int("sessions", 40, "distinct conversation prefixes in the workload")
	seed := flag.Int64("seed", 1, "RNG seed for session arrival order (reproducible)")
	model := flag.String("model", "glasshouse", "model name")
	flag.Parse()

	// Each session has its own long prefix (a conversation's shared context).
	// Requests reuse sessions, so a replica that keeps a session's prefix cached
	// serves it cheaply; one that keeps evicting it pays the prefill cost again.
	prefixes := make([]string, *sessions)
	for s := range prefixes {
		prefixes[s] = buildPrefix(s, 64)
	}

	switch *mode {
	case "local":
		replicas := []string{*a, *b}
		// Baseline: round-robin by request index — ignores which replica holds
		// the session, so sessions scatter across the pool and thrash caches.
		roundRobin := func(i, _ int) string { return replicas[i%len(replicas)] }
		// KV-aware: route each session to its owner replica (what the EPP does
		// via prefix-cache scoring), so each replica caches a stable subset.
		kvAware := func(_, sess int) string { return replicas[sess%len(replicas)] }

		// Identical arrival order for both strategies — only routing differs.
		arrivals := arrivalOrder(*n, *sessions, *seed)
		rr := run(arrivals, *model, prefixes, roundRobin)
		kv := run(arrivals, *model, prefixes, kvAware)
		report("round-robin (baseline)", rr)
		report("kv-cache-aware (EPP)", kv)
		delta(rr, kv)

	case "gateway":
		if *gw == "" {
			log.Fatal("mode=gateway requires --gateway")
		}
		arrivals := arrivalOrder(*n, *sessions, *seed)
		res := run(arrivals, *model, prefixes, func(_, _ int) string { return *gw })
		report("gateway", res)

	default:
		log.Fatalf("unknown mode %q", *mode)
	}
}

// arrivalOrder is the session id served at each step, in a fixed random order
// uncorrelated with the round-robin index — as real traffic would be.
func arrivalOrder(n, sessions int, seed int64) []int {
	rng := rand.New(rand.NewSource(seed))
	order := make([]int, n)
	for i := range order {
		order[i] = rng.Intn(sessions)
	}
	return order
}

func run(arrivals []int, model string, prefixes []string, pick func(i, sess int) string) []time.Duration {
	out := make([]time.Duration, 0, len(arrivals))
	for i, sess := range arrivals {
		body := req(model, prefixes[sess], fmt.Sprintf("turn-%d unique tokens here", i))
		d, err := ttft(pick(i, sess), body)
		if err != nil {
			log.Printf("request %d failed: %v", i, err)
			continue
		}
		out = append(out, d)
	}
	return out
}

// ttft sends one streaming request and returns time to first content token.
func ttft(url string, body []byte) (time.Duration, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	r, _ := http.NewRequestWithContext(ctx, http.MethodPost, url+"/v1/chat/completions", bytes.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	start := time.Now()
	resp, err := http.DefaultClient.Do(r)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	sc := bufio.NewScanner(resp.Body)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if strings.HasPrefix(line, "data:") && strings.Contains(line, "\"content\"") {
			return time.Since(start), nil
		}
	}
	return 0, fmt.Errorf("no content token received")
}

func req(model, prefix, suffix string) []byte {
	m := map[string]any{
		"model":  model,
		"stream": true,
		"messages": []map[string]string{
			{"role": "system", "content": prefix},
			{"role": "user", "content": suffix},
		},
	}
	buf, _ := json.Marshal(m)
	return buf
}

func buildPrefix(session, tokens int) string {
	parts := make([]string, tokens)
	for i := range parts {
		parts[i] = fmt.Sprintf("s%d.ctx%d", session, i)
	}
	return fmt.Sprintf("You are assistant for session %d. ", session) + strings.Join(parts, " ")
}

func report(label string, ds []time.Duration) {
	if len(ds) == 0 {
		fmt.Printf("%-26s no samples\n", label)
		return
	}
	sort.Slice(ds, func(i, j int) bool { return ds[i] < ds[j] })
	fmt.Printf("%-26s mean=%6.1fms  p50=%6.1fms  p90=%6.1fms  p99=%6.1fms  n=%d\n",
		label, ms(mean(ds)), ms(pct(ds, 0.50)), ms(pct(ds, 0.90)), ms(pct(ds, 0.99)), len(ds))
}

func delta(rr, kv []time.Duration) {
	if len(rr) == 0 || len(kv) == 0 {
		return
	}
	rm, km := ms(mean(rr)), ms(mean(kv))
	fmt.Printf("\nTTFT mean improvement: %.1fms -> %.1fms  (%.0f%% lower)\n",
		rm, km, (rm-km)/rm*100)
}

func mean(ds []time.Duration) time.Duration {
	var sum time.Duration
	for _, d := range ds {
		sum += d
	}
	return sum / time.Duration(len(ds))
}

func pct(sorted []time.Duration, p float64) time.Duration {
	if len(sorted) == 0 {
		return 0
	}
	i := int(p * float64(len(sorted)-1))
	return sorted[i]
}

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000.0 }
