// Streaming client for the Go BFF. Talks OpenAI-style SSE:
// POST /v1/chat/completions {stream:true} -> data: {choices:[{delta:{content}}]}
//
// When the BFF (or the gateway/engine behind it) isn't reachable, we fall back
// to a clearly-labeled local demo stream so the UI is explorable without a
// cluster. The fallback never pretends to be a real model.

const BFF = import.meta.env.VITE_BFF_URL || ""; // "" => same-origin, Vite proxies /v1

export async function streamChat(messages, cb) {
  try {
    const res = await fetch(`${BFF}/v1/chat/completions`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ model: "glasshouse", stream: true, messages }),
    });
    if (!res.ok || !res.body) throw new Error(`BFF returned ${res.status}`);

    const reader = res.body.getReader();
    const decoder = new TextDecoder();
    let buf = "";
    let first = true;

    while (true) {
      const { value, done } = await reader.read();
      if (done) break;
      buf += decoder.decode(value, { stream: true });
      const lines = buf.split("\n");
      buf = lines.pop() || "";
      for (const line of lines) {
        const s = line.trim();
        if (!s.startsWith("data:")) continue;
        const payload = s.slice(5).trim();
        if (payload === "[DONE]") { cb.onDone?.(); return; }
        try {
          const tok = JSON.parse(payload)?.choices?.[0]?.delta?.content;
          if (tok) {
            if (first) { cb.onFirstToken?.(); first = false; }
            cb.onToken?.(tok);
          }
        } catch { /* ignore keep-alive / partial lines */ }
      }
    }
    cb.onDone?.();
  } catch (err) {
    await demoStream(messages, cb, err);
  }
}

// Labeled offline fallback — not a real model.
async function demoStream(messages, cb, err) {
  cb.onFallback?.(err?.message || "BFF unreachable");
  const last = messages[messages.length - 1]?.content || "";
  const text =
    `[demo mode — BFF not reachable] You asked: "${last.slice(0, 80)}". ` +
    `In a live deployment this text streams from vLLM back up through the engine, ` +
    `serving replica, EPP, and gateway. Start the backend with ./go backend to see real tokens.`;
  const toks = text.split(/(\s+)/);
  let first = true;
  for (const t of toks) {
    if (first) { cb.onFirstToken?.(); first = false; }
    cb.onToken?.(t);
    await new Promise((r) => setTimeout(r, 22));
  }
  cb.onDone?.();
}
