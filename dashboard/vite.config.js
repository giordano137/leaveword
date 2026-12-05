import { svelte } from "@sveltejs/vite-plugin-svelte";
import { defineConfig } from "vite";

// Relative paths, so the server can serve the dashboard from any prefix.
// No inlined assets: the Content Security Policy allows files of the own origin only.
export default defineConfig({
  base: "./",
  plugins: [svelte()],
  build: { assetsInlineLimit: 0 },
});
