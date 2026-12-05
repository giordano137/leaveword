import { svelte } from "@sveltejs/vite-plugin-svelte";
import { defineConfig } from "vite";

// The preview runs the widget's own source. The widget imports its style sheet
// as text, which Vite writes as "?inline".
const widgetStyles = {
  name: "widget-styles-as-text",
  enforce: "pre",
  resolveId(source, importer) {
    if (source === "./styles.css" && importer?.includes("/widget/src/")) {
      return this.resolve(source + "?inline", importer, { skipSelf: true });
    }
  },
};

// Relative paths, so the server can serve the dashboard from any prefix.
// No inlined assets: the Content Security Policy allows files of the own origin only.
export default defineConfig({
  base: "./",
  plugins: [widgetStyles, svelte()],
  build: { assetsInlineLimit: 0 },
  server: { fs: { allow: [".", "../widget/src"] } },
});
