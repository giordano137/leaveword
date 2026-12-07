import { readFileSync } from "node:fs";
import { build } from "esbuild";

const notice = "/*! leaveword widget, Copyright (c) 2026 Bruno Deanoz, Apache License 2.0, https://github.com/giordano137/leaveword */";
const outfile = "../server/internal/widgetjs/dist/widget.js";

await build({
  entryPoints: ["src/element.ts"],
  bundle: true,
  minify: true,
  format: "esm",
  target: "es2022",
  loader: { ".css": "text" },
  // A copy of this file on another site carries its licence with it. Minifying removes every
  // comment, so the notice is added here. Apache-2.0 asks for it when the file is passed on.
  banner: { js: notice },
  outfile,
});

// The build fails if the notice is not the first thing in the file.
if (!readFileSync(outfile, "utf8").startsWith(notice)) {
  console.error("widget.js lost its licence notice");
  process.exit(1);
}
