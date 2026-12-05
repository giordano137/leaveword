<script lang="ts">
  import { codesFile } from "../lib/codes.ts";
  import { t } from "../lib/settings.svelte.ts";

  let { codes, email = "" }: { codes: string[]; email?: string } = $props();
  let note = $state("");

  const file = () => codesFile(codes, location.origin, email, new Date());

  function download() {
    const { name, text } = file();
    const url = URL.createObjectURL(new Blob([text], { type: "text/plain" }));
    Object.assign(document.createElement("a"), { href: url, download: name }).click();
    // Later: some browsers read the address after the click has returned.
    setTimeout(() => URL.revokeObjectURL(url), 10_000);
  }

  async function copy() {
    try {
      await navigator.clipboard.writeText(codes.join("\n"));
      note = t("codesCopied");
    } catch {
      note = t("copyFailed");
    }
  }
</script>

<ul>
  {#each codes as code (code)}<li>{code}</li>{/each}
</ul>
<div class="actions">
  <button type="button" onclick={download}>{t("download")}</button>
  <button type="button" onclick={copy}>{t("copy")}</button>
</div>
<p role="status">{note}</p>

<style>
  ul { columns: 2; margin: 0 0 10px; padding: 12px 18px; list-style: none; font: 600 15px/2 ui-monospace, monospace; background: color-mix(in oklab, var(--ink) 8%, transparent); border-radius: 10px; }
  .actions { display: flex; gap: 8px; }
  button { flex: 1; min-height: 40px; padding: 6px 14px; color: inherit; background: none; border: 1px solid color-mix(in oklab, var(--ink) 30%, transparent); border-radius: 10px; }
  button:hover { background: color-mix(in oklab, var(--ink) 10%, transparent); }
  p { min-height: 1.5em; margin: 6px 0 8px; font-size: 14px; color: var(--dim); }
</style>
