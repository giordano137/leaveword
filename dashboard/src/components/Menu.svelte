<script lang="ts">
  import type { Snippet } from "svelte";

  // A button with a menu under it. The popover of the browser closes on Escape and on a click outside.
  let { id, label, children, button }: { id: string; label: string; button: Snippet; children: Snippet<[() => void]> } = $props();
  let trigger: HTMLButtonElement;
  let menu: HTMLDivElement;

  // Set from a script, which the Content Security Policy allows, an attribute in the page it would not.
  function place() {
    const at = trigger.getBoundingClientRect();
    menu.style.top = `${at.bottom + 4}px`;
    menu.style.left = `${Math.max(8, Math.min(at.left, innerWidth - menu.offsetWidth - 8))}px`;
  }
</script>

<button class="trigger" bind:this={trigger} popovertarget={id} aria-label={label} title={label}>{@render button()}</button>
<div {id} class="menu" popover bind:this={menu} ontoggle={(e) => e.newState === "open" && place()}>
  {@render children(() => menu.hidePopover())}
</div>

<style>
  .trigger { display: inline-flex; align-items: center; justify-content: center; gap: 7px; min-width: 38px; min-height: 38px; padding: 0 10px; border: 0; border-radius: 9px; background: none; color: var(--dim); }
  .trigger:hover { background: var(--wash); color: var(--ink); }
  .menu { position: fixed; inset: auto; margin: 0; min-width: 200px; max-width: calc(100vw - 16px); max-height: 70dvh; padding: 5px; color: var(--ink); background: var(--raised); border: 1px solid var(--line); border-radius: 12px; box-shadow: var(--far); }
  .menu :global(button) { display: flex; align-items: center; gap: 10px; width: 100%; min-height: 38px; padding: 5px 10px; text-align: left; border: 0; border-radius: 8px; background: none; overflow-wrap: anywhere; }
  .menu :global(button:hover) { background: var(--wash); }
  .menu :global(button[aria-pressed="true"]) { font-weight: 700; }
  .menu :global(hr) { margin: 5px 4px; border: 0; border-top: 1px solid var(--line); }
</style>
