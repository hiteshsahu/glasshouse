import { createTheme } from "@mui/material/styles";

// Dark, technical theme. Green accent for the request hot path,
// amber for the control plane — matching the SPEC's two-lane framing.
const theme = createTheme({
  palette: {
    mode: "dark",
    background: { default: "#0a0e13", paper: "#111820" },
    primary: { main: "#76b900" }, // NVIDIA-adjacent green = hot path
    secondary: { main: "#e0a458" }, // amber = control plane
    text: { primary: "#e6edf3", secondary: "#7d8b99" },
    divider: "#1d2a36",
  },
  shape: { borderRadius: 10 },
  typography: {
    fontFamily: "-apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif",
    fontSize: 13.5,
  },
  components: {
    MuiPaper: { styleOverrides: { root: { backgroundImage: "none" } } },
    MuiCssBaseline: {
      styleOverrides: {
        "::-webkit-scrollbar": { width: 8 },
        "::-webkit-scrollbar-thumb": { background: "#1d2a36", borderRadius: 4 },
      },
    },
  },
});

export const mono = "ui-monospace, 'SF Mono', Menlo, Consolas, monospace";

export default theme;
