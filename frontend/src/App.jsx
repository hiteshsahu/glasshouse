import { useState } from "react";
import { AppBar, Toolbar, Box, Typography, Avatar } from "@mui/material";
import BoltIcon from "@mui/icons-material/Bolt";
import ChatPanel from "./components/ChatPanel";
import InferencePipeline from "./components/InferencePipeline";
import { streamChat } from "./api";
import { HOT_PATH } from "./stages";
import { mono } from "./theme";

const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
const ENGINE = HOT_PATH.findIndex((s) => s.id === "engine");

export default function App() {
  const [messages, setMessages] = useState([
    { role: "assistant", text: "Ask me anything. Watch the request travel down the stack, then stream back." },
  ]);
  const [input, setInput] = useState("");
  const [busy, setBusy] = useState(false);
  const [active, setActive] = useState(-1);
  const [metrics, setMetrics] = useState({ replica: "replica-3", kvHit: 0, queue: 0, batch: 0, tps: 0 });
  const [fallback, setFallback] = useState(null);

  async function onSend() {
    const prompt = input.trim();
    if (!prompt || busy) return;
    setInput("");
    setBusy(true);
    setFallback(null);

    const history = [...messages.filter((m) => m.role !== "system"), { role: "user", text: prompt }];
    setMessages((m) => [...m, { role: "user", text: prompt }]);
    setMetrics({
      replica: `replica-${1 + Math.floor(Math.random() * 4)}`,
      kvHit: 40 + Math.floor(Math.random() * 55),
      queue: Math.floor(Math.random() * 6),
      batch: 3 + Math.floor(Math.random() * 12),
      tps: 0,
    });

    // Animate the request down to the engine.
    for (let i = 0; i <= ENGINE; i++) { setActive(i); await sleep(i === ENGINE ? 250 : 460); }

    // Stream the real response from the BFF as "decode".
    let acc = "";
    let started = 0;
    let count = 0;
    setMessages((m) => [...m, { role: "assistant", text: "" }]);

    await streamChat(
      history.map((m) => ({ role: m.role, content: m.text })),
      {
        onFirstToken: () => { started = Date.now(); setActive(HOT_PATH.length - 1); },
        onToken: (t) => {
          acc += t; count++;
          const secs = (Date.now() - started) / 1000 || 0.001;
          setMetrics((mm) => ({ ...mm, tps: Math.round(count / secs) }));
          setMessages((m) => {
            const c = m.slice();
            c[c.length - 1] = { ...c[c.length - 1], role: "assistant", text: acc };
            return c;
          });
        },
        onFallback: (reason) => {
          setFallback(reason);
          setMessages((m) => {
            const c = m.slice();
            c[c.length - 1] = { ...c[c.length - 1], fallback: reason };
            return c;
          });
        },
        onDone: () => {},
      }
    );

    // Response travels back up the path.
    for (let i = HOT_PATH.length - 1; i >= 0; i--) { setActive(i); await sleep(110); }
    setActive(-1);
    setBusy(false);
  }

  return (
    <Box sx={{ display: "flex", flexDirection: "column", height: "100vh" }}>
      <AppBar position="static" elevation={0} sx={{ bgcolor: "background.paper", borderBottom: 1, borderColor: "divider" }}>
        <Toolbar variant="dense" sx={{ gap: 1.25 }}>
          <Avatar variant="rounded" sx={{ bgcolor: "primary.main", color: "#0a0e13", width: 30, height: 30 }}>
            <BoltIcon sx={{ fontSize: 20 }} />
          </Avatar>
          <Box>
            <Typography sx={{ fontWeight: 700, fontSize: 15, lineHeight: 1.1 }}>Glass House — Inference Request Path</Typography>
            <Typography sx={{ fontFamily: mono, fontSize: 11, color: "text.secondary" }}>
              UI → BFF → Gateway → EPP → serving → engine → GPU, and back
            </Typography>
          </Box>
        </Toolbar>
      </AppBar>

      <Box sx={{ display: "flex", flex: 1, minHeight: 0 }}>
        <Box sx={{ flex: "1 1 44%", minWidth: 320 }}>
          <ChatPanel
            messages={messages} input={input} setInput={setInput}
            onSend={onSend} busy={busy}
            stageLabel={active >= 0 ? HOT_PATH[active].label : ""}
          />
        </Box>
        <Box sx={{ flex: "1 1 56%" }}>
          <InferencePipeline active={active} metrics={metrics} fallback={fallback} />
        </Box>
      </Box>
    </Box>
  );
}
