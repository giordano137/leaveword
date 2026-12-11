import type { Box } from "./admin.ts";

/** The box of the inbox that is shown. The sidebar chooses it, the inbox lists it. */
export const view = $state({ box: "open" as Box });
