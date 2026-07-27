# Glass House — frontend

React + Vite + Material UI. A ChatGPT-style chat on the left; the live inference
request path on the right, animating each stage as a request travels
UI → BFF → Gateway → EPP → serving → engine → GPU and streams back.

The chat talks to the **Go BFF** (`/v1/chat/completions`, streaming SSE) — not to
any model API directly — so the UI exercises the real architecture. If the BFF
isn't running, it drops into a clearly-labeled demo stream so the UI stays
explorable without a cluster.

## Run

```bash
cp .env.example .env          # set VITE_BFF_URL if the BFF isn't on :8080
npm install
npm run dev                   # http://localhost:5173  (proxies /v1 to the BFF)
```

Start the backend alongside it:

```bash
./go backend                  # BFF on :8080  (from repo root)
```

## Layout

```
src/
  api.js                 BFF SSE client (+ labeled offline fallback)
  stages.js              hot-path & control-plane stage config
  theme.js               MUI dark theme (green = hot path, amber = control plane)
  components/
    ChatPanel.jsx        chat UI + streaming assistant bubble
    InferencePipeline.jsx animated stack view
  App.jsx                orchestration: animate the path, stream the response
```

Build: `npm run build` → `dist/`.
