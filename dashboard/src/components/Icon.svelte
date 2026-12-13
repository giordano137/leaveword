<script lang="ts" module>
  // Drawn as strokes on a 24 grid. Inline, so nothing is fetched.
  const paths = {
    open: "M4 13h4l1.5 3h5L16 13h4M4 13l3-8h10l3 8v6H4z",
    done: "M21 12a9 9 0 1 1-18 0 9 9 0 0 1 18 0zM8 12.500l2.700 2.700L16 9.800",
    starred: "M12 3.2l2.7 5.5 6 .9-4.35 4.2 1 6L12 17l-5.35 2.8 1-6L3.3 9.6l6-.9z",
    spam: "M8.500 3h7L21 8.500v7L15.500 21h-7L3 15.500v-7zM12 8v5M12 16.500h.01",
    design: "M4 20l1-4L16 5l3 3L8 19z",
    settings: "M4 8h10M18 8h2M4 16h2M10 16h10M18 8a2 2 0 1 1-4 0 2 2 0 0 1 4 0zM10 16a2 2 0 1 1-4 0 2 2 0 0 1 4 0z",
    feedback: "M4 5h16v11H10l-5 4v-4H4z",
    idea: "M9 18h6M10 21h4M12 3a6 6 0 0 0-3.500 10.900c.5.4.9 1.200 1 2.100h5c.1-.9.5-1.700 1-2.100A6 6 0 0 0 12 3z",
    // The widget draws a star for a wish. Here the star means highlighted.
    wish: "M12 20s-7.500-4.600-7.500-10.200A4 4 0 0 1 12 7.600a4 4 0 0 1 7.500 2.200C19.500 15.400 12 20 12 20z",
    question: "M21 12a9 9 0 1 1-18 0 9 9 0 0 1 18 0zM9.600 9.500a2.500 2.500 0 1 1 3.500 2.300c-.7.3-1.100.9-1.100 1.600M12 16.600h.01",
    filter: "M4 6h16M7 12h10M10 18h4",
    key: "M12 15a4 4 0 1 1-8 0 4 4 0 0 1 8 0zM11 12l8-8M16 7l3 3",
    lock: "M6 11h12v9H6zM8.500 11V8a3.500 3.500 0 0 1 7 0v3",
    device: "M4 5h16v11H4zM9 20h6",
    sun: "M16 12a4 4 0 1 1-8 0 4 4 0 0 1 8 0zM12 3v2M12 19v2M3 12h2M19 12h2M5.600 5.600L7 7M17 17l1.400 1.400M5.600 18.400L7 17M17 7l1.400-1.400",
    people: "M12 8.500a3 3 0 1 1-6 0 3 3 0 0 1 6 0zM3 19c.6-3.500 3-5.200 6-5.200s5.400 1.700 6 5.200M16 5.800a3 3 0 0 1 0 5.600M18 14.200c1.700.7 2.700 2.300 3 4.800",
    mail: "M4 6h16v12H4zM4 7l8 6 8-6",
    code: "M9 8l-5 4 5 4M15 8l5 4-5 4",
    copy: "M9 9h11v11H9zM5 15V4h11",
    trash: "M4 7h16M9 7V4h6v3M6 7l1 13h10l1-13",
    close: "M6 6l12 12M18 6L6 18",
    more: "M5 12h.01M12 12h.01M19 12h.01",
    back: "M15 5l-7 7 7 7",
    up: "M6 15l6-6 6 6",
    down: "M6 9l6 6 6-6",
    choose: "M8 10l4-4 4 4M8 14l4 4 4-4",
  };
  export type IconName = keyof typeof paths;
</script>

<script lang="ts">
  let { name, filled = false, size = 17 }: { name: IconName; filled?: boolean; size?: number } = $props();
</script>

<svg class:filled class:bold={name === "more"} viewBox="0 0 24 24" width={size} height={size} aria-hidden="true"><path d={paths[name]} /></svg>

<style>
  svg { flex: none; fill: none; stroke: currentColor; stroke-width: 1.7; stroke-linecap: round; stroke-linejoin: round; }
  .bold { stroke-width: 3; }
  .filled { fill: var(--new); stroke: color-mix(in oklab, var(--new), black 30%); }
</style>
