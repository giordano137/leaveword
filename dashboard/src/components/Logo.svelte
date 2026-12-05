<script lang="ts">
  // "light" is for dark ground.
  let { light = false }: { light?: boolean } = $props();
</script>

<!-- A slip with a folded corner: what a reader leaves behind. -->
<svg class:light viewBox="0 0 32 32" width="30" height="30" aria-hidden="true">
  <path class="sheet" d="M5 3h16l6 6v18a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2z" />
  <path class="fold" d="M21 3l6 6h-6z" />
  <path class="lines" d="M8 17h14M8 22h8" />
</svg>

<style>
  .sheet { fill: oklch(0.58 0.095 200); }
  .fold { fill: var(--new); }
  .lines { stroke: oklch(0.98 0.008 215); stroke-width: 2.4; stroke-linecap: round; }
  .light .sheet { fill: oklch(0.98 0.008 215); }
  .light .lines { stroke: oklch(0.58 0.095 200); }
</style>
