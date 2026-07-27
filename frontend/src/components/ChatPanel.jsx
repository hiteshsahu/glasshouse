import { useEffect, useRef } from "react";
import { Box, Paper, TextField, IconButton, Typography, Chip } from "@mui/material";
import SendIcon from "@mui/icons-material/Send";
import { mono } from "../theme";

export default function ChatPanel({ messages, input, setInput, onSend, busy, stageLabel }) {
  const endRef = useRef(null);
  useEffect(() => { endRef.current?.scrollIntoView({ behavior: "smooth" }); }, [messages]);

  return (
    <Box sx={{ display: "flex", flexDirection: "column", height: "100%", borderRight: 1, borderColor: "divider" }}>
      <Box sx={{ flex: 1, overflowY: "auto", p: 2, display: "flex", flexDirection: "column", gap: 1.5 }}>
        {messages.map((m, i) => (
          <Box key={i} sx={{ display: "flex", justifyContent: m.role === "user" ? "flex-end" : "flex-start" }}>
            <Paper
              elevation={0}
              sx={{
                maxWidth: "82%", px: 1.75, py: 1.25, lineHeight: 1.55,
                bgcolor: m.role === "user" ? "#1a2733" : "background.paper",
                border: 1, borderColor: "divider", whiteSpace: "pre-wrap", wordBreak: "break-word",
              }}
            >
              {m.text}
              {m.fallback && (
                <Typography sx={{ mt: 0.75, fontFamily: mono, fontSize: 10, color: "secondary.main" }}>
                  demo mode — {m.fallback}
                </Typography>
              )}
            </Paper>
          </Box>
        ))}
        {busy && stageLabel && (
          <Chip
            size="small"
            label={`request at: ${stageLabel}`}
            sx={{ alignSelf: "flex-start", fontFamily: mono, fontSize: 11, color: "primary.main", borderColor: "primary.main" }}
            variant="outlined"
          />
        )}
        <div ref={endRef} />
      </Box>

      <Box sx={{ p: 1.5, borderTop: 1, borderColor: "divider", display: "flex", gap: 1 }}>
        <TextField
          fullWidth size="small" multiline maxRows={4}
          placeholder="Send a prompt through the stack…"
          value={input}
          onChange={(e) => setInput(e.target.value)}
          onKeyDown={(e) => { if (e.key === "Enter" && !e.shiftKey) { e.preventDefault(); onSend(); } }}
        />
        <IconButton color="primary" onClick={onSend} disabled={busy || !input.trim()} sx={{ alignSelf: "flex-end" }}>
          <SendIcon />
        </IconButton>
      </Box>
    </Box>
  );
}
