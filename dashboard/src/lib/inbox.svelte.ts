import type { Box } from "./admin.ts";

/**
 * What the sidebar and the inbox share: the shown box, and the submission being dragged onto
 * another box. The inbox sets drop, it knows how to move one.
 */
export const view = $state({ box: "open" as Box, dragged: null as number | null, drop: null as ((box: Box) => void) | null });
