import { build } from "esbuild";

await build({
  entryPoints: ["src/element.ts"],
  bundle: true,
  minify: true,
  format: "esm",
  target: "es2022",
  loader: { ".css": "text" },
  outfile: "../server/internal/widgetjs/dist/widget.js",
});
