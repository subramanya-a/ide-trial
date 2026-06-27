import { defineConfig } from "vite";
import vue from "@vitejs/plugin-vue";

export default defineConfig({
  base: "./",
  plugins: [vue()],
  server: {
    port: 34116,
    strictPort: false,
  },
  build: {
    // Keep embedded production assets outside the Vite app root so the dev
    // server does not watch and reload the same directory that Go embeds.
    outDir: "../frontend_dist_embed",
    emptyOutDir: true,
  },
});
