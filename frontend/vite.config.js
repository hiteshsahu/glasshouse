import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

// Dev proxy: forward /v1 to the Go BFF so the browser has no CORS worries.
export default defineConfig({
  plugins: [react()],
  server: {
    port: 5173,
    proxy: {
      "/v1": { target: process.env.VITE_BFF_URL || "http://localhost:8080", changeOrigin: true },
    },
  },
});
