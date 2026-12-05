// A light subset of Markdown: headings, lists, bold, italic and code. No links,
// images or HTML. The result is data. Components print every piece as text.
export type Span = { style: "plain" | "bold" | "italic" | "code"; text: string };
export type Block =
  | { kind: "text" | "heading"; spans: Span[] }
  | { kind: "list"; ordered: boolean; start: number; items: Span[][] }
  | { kind: "code"; text: string };

// A single "*" inside a word or a sum such as 2*3*4 stays as it is.
const marks = /(`[^`\n]+`|\*\*[^*\n]+\*\*|(?<![\w*])\*[^*\s\n](?:[^*\n]*[^*\s\n])?\*(?![\w*]))/;

export function spans(line: string): Span[] {
  return line
    .split(marks)
    .map((part, i): Span => {
      if (i % 2 === 0) return { style: "plain", text: part };
      if (part.startsWith("`")) return { style: "code", text: part.slice(1, -1) };
      if (part.startsWith("**")) return { style: "bold", text: part.slice(2, -2) };
      return { style: "italic", text: part.slice(1, -1) };
    })
    .filter((s) => s.text !== "");
}

export function blocks(source: string): Block[] {
  const out: Block[] = [];
  let text: string[] = [];
  let code: string[] | null = null;
  const flush = () => {
    const joined = text.join("\n").replace(/^\n+|\n+$/g, "");
    if (joined) out.push({ kind: "text", spans: spans(joined) });
    text = [];
  };

  for (const line of source.replace(/\r\n?/g, "\n").split("\n")) {
    if (line.trimStart().startsWith("```")) {
      if (code) out.push({ kind: "code", text: code.join("\n") });
      else flush();
      code = code ? null : [];
      continue;
    }
    if (code) {
      code.push(line);
      continue;
    }
    const heading = /^#{1,6} +(.+)$/.exec(line);
    const item = /^ *(?:([-*])|(\d{1,4})[.)]) +(.+)$/.exec(line);
    if (heading) {
      flush();
      out.push({ kind: "heading", spans: spans(heading[1]!) });
    } else if (item) {
      flush();
      const ordered = item[2] !== undefined;
      const last = out[out.length - 1];
      if (last?.kind === "list" && last.ordered === ordered) last.items.push(spans(item[3]!));
      else out.push({ kind: "list", ordered, start: Number(item[2] ?? 1), items: [spans(item[3]!)] });
    } else if (line.trim() === "") {
      flush();
    } else {
      text.push(line);
    }
  }
  // A code fence that was never closed loses nothing.
  if (code) out.push({ kind: "code", text: code.join("\n") });
  flush();
  return out;
}
