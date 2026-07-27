import { useState } from "react";
import { Box, Paper, Typography, Collapse, Chip } from "@mui/material";
import ArrowDownwardIcon from "@mui/icons-material/ArrowDownward";
import VerifiedUserIcon from "@mui/icons-material/VerifiedUser";
import WarningAmberIcon from "@mui/icons-material/WarningAmber";
import { HOT_PATH, CONTROL_PLANE } from "../stages";
import { mono } from "../theme";

export default function InferencePipeline({ active, metrics, fallback }) {
  const [openCP, setOpenCP] = useState(null);

  return (
    <Box sx={{ height: "100%", overflowY: "auto", p: 2 }}>
      <Box sx={{ display: "flex", alignItems: "center", justifyContent: "space-between", gap: 1 }}>
        <Lane icon={<ArrowDownwardIcon sx={{ fontSize: 14 }} />} color="primary.main"
          text="HOT PATH · per request / per token" />
        {fallback && (
          <Chip
            icon={<WarningAmberIcon sx={{ fontSize: 14 }} />}
            size="small"
            label={`DEMO — ${fallback}`}
            sx={{
              fontFamily: mono, fontSize: 10, color: "secondary.main",
              borderColor: "secondary.main", mb: 1.25,
            }}
            variant="outlined"
          />
        )}
      </Box>

      {HOT_PATH.map((s, i) => {
        const on = active === i;
        const passed = active > i;
        // The active glow means "a real GPU/engine did this" — when we're
        // actually in the offline demoStream() fallback (api.js), the last
        // step still lights up (onFirstToken fires either way), so it must
        // look distinctly different: amber/warning, not the green "real" glow.
        const isFake = on && fallback;
        const Icon = s.icon;
        // Visibly-a-gradient at rest (not just a flash on activation); a
        // brighter green gradient glow while the request is at this step —
        // one accent, not a rainbow, so "flow" reads as intensity, not a
        // color-per-step.
        const cardBg = isFake
          ? "linear-gradient(135deg, rgba(224,164,88,0.32) 0%, #2a1f10 45%, #17130d 100%)"
          : on
            ? "linear-gradient(135deg, rgba(160,224,0,0.30) 0%, #14280f 45%, #0d1712 100%)"
            : "linear-gradient(135deg, #212f3d 0%, #141c26 50%, #0a0e13 100%)";
        const iconBg = isFake
          ? "linear-gradient(135deg, #f0c479 0%, #a5741f 100%)"
          : on
            ? "linear-gradient(135deg, #c3f53d 0%, #5c8f00 100%)"
            : "linear-gradient(135deg, #33506b 0%, #0a121a 100%)";
        const activeColor = isFake ? "secondary.main" : "primary.main";
        return (
          <Box key={s.id}>
            <Paper
              elevation={0}
              sx={{
                display: "flex", gap: 1.5, p: 1.25,
                border: 1, borderColor: on ? activeColor : "divider",
                background: cardBg,
                boxShadow: isFake
                  ? "0 0 22px -4px rgba(224,164,88,0.45)"
                  : on ? "0 0 22px -4px rgba(118,185,0,0.4)" : "none",
                transition: "all .25s",
              }}
            >
              <Box sx={{
                width: 34, height: 34, borderRadius: 1, flexShrink: 0,
                display: "grid", placeItems: "center",
                background: iconBg,
                color: on ? "#0a0e13" : "primary.main",
                border: 1, borderColor: on ? activeColor : "divider", transition: "all .25s",
              }}>
                <Icon sx={{ fontSize: 19 }} />
              </Box>
              <Box sx={{ minWidth: 0, flex: 1 }}>
                <Box sx={{ display: "flex", justifyContent: "space-between", alignItems: "baseline", gap: 1 }}>
                  <Typography sx={{ fontWeight: 600 }}>{s.label}</Typography>
                  <Typography noWrap sx={{ fontFamily: mono, fontSize: 10.5, color: "text.secondary" }}>{s.sub}</Typography>
                </Box>
                <Typography sx={{ fontSize: 12, color: "text.secondary", lineHeight: 1.45, mt: 0.4 }}>{s.detail}</Typography>
                {isFake && (
                  <Typography sx={{ fontFamily: mono, fontSize: 11, color: "secondary.main", mt: 0.6 }}>
                    ▸ simulated — no real GPU reached
                  </Typography>
                )}
                {on && !fallback && s.dyn && (
                  <Typography sx={{ fontFamily: mono, fontSize: 11, color: "primary.main", mt: 0.6 }}>
                    ▸ {s.dyn(metrics)}
                  </Typography>
                )}
              </Box>
            </Paper>
            {i < HOT_PATH.length - 1 && (
              <Box sx={{ display: "flex", justifyContent: "center", height: 12 }}>
                <Box sx={{
                  width: 2,
                  background: passed || on
                    ? fallback
                      ? "linear-gradient(180deg, #e0a458 0%, rgba(224,164,88,0.25) 100%)"
                      : "linear-gradient(180deg, #a6ea00 0%, rgba(118,185,0,0.25) 100%)"
                    : undefined,
                  bgcolor: passed || on ? undefined : "divider",
                  transition: "all .25s",
                }} />
              </Box>
            )}
          </Box>
        );
      })}

      <Box sx={{ mt: 2.5 }}>
        <Lane icon={<VerifiedUserIcon sx={{ fontSize: 14 }} />} color="secondary.main"
          text="CONTROL PLANE · off the request hot path" />
      </Box>

      <Box sx={{ display: "grid", gap: 1 }}>
        {CONTROL_PLANE.map((c) => {
          const open = openCP === c.id;
          const Icon = c.icon;
          return (
            <Paper key={c.id} elevation={0} onClick={() => setOpenCP(open ? null : c.id)}
              sx={{
                p: 1.25, cursor: "pointer", border: "1px dashed",
                borderColor: open ? "secondary.main" : "divider",
                bgcolor: open ? "#1a140a" : "transparent", transition: "all .2s",
              }}>
              <Box sx={{ display: "flex", alignItems: "center", gap: 1.25 }}>
                <Icon sx={{ fontSize: 18, color: "secondary.main" }} />
                <Typography sx={{ fontWeight: 600, fontSize: 13 }}>{c.label}</Typography>
                <Typography sx={{ ml: "auto", fontFamily: mono, fontSize: 10.5, color: "text.secondary" }}>{c.sub}</Typography>
              </Box>
              <Collapse in={open}>
                <Typography sx={{ fontSize: 12, color: "text.secondary", lineHeight: 1.5, mt: 0.9 }}>{c.note}</Typography>
              </Collapse>
            </Paper>
          );
        })}
      </Box>

      <Typography sx={{ fontFamily: mono, fontSize: 10.5, color: "#4a5a68", mt: 1.5, lineHeight: 1.5 }}>
        The control plane decides whether pods get GPUs and how many replicas exist. It never touches an individual request — that distinction is the point.
      </Typography>
    </Box>
  );
}

function Lane({ icon, color, text }) {
  return (
    <Box sx={{ display: "flex", alignItems: "center", gap: 0.75, mb: 1.25, color }}>
      {icon}
      <Typography sx={{ fontFamily: mono, fontSize: 11, letterSpacing: 1 }}>{text}</Typography>
    </Box>
  );
}
