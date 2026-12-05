<script lang="ts">
  import { blocks, type Span } from "../lib/light.ts";

  let { source }: { source: string } = $props();
</script>

{#snippet line(parts: Span[])}
  {#each parts as part}{#if part.style === "bold"}<strong>{part.text}</strong>{:else if part.style === "italic"}<em>{part.text}</em>{:else if part.style === "code"}<code>{part.text}</code>{:else}{part.text}{/if}{/each}
{/snippet}

{#each blocks(source) as block}
  {#if block.kind === "heading"}
    <p class="heading">{@render line(block.spans)}</p>
  {:else if block.kind === "code"}
    <pre>{block.text}</pre>
  {:else if block.kind === "list"}
    <svelte:element this={block.ordered ? "ol" : "ul"} start={block.ordered ? block.start : undefined}>
      {#each block.items as item}<li>{@render line(item)}</li>{/each}
    </svelte:element>
  {:else}
    <p class="text">{@render line(block.spans)}</p>
  {/if}
{/each}

<style>
  p, ul, ol, pre { margin: 0 0 0.7em; }
  p.text { white-space: pre-wrap; }
  .heading { font-weight: 700; }
  ul, ol { padding-left: 1.4em; }
  code, pre { font-family: ui-monospace, monospace; font-size: 0.88em; background: var(--paper); border-radius: 6px; }
  code { padding: 1px 5px; }
  pre { padding: 12px 14px; overflow-x: auto; }
</style>
