// Between the fields of the page and the document of the server.
import type { DesignDoc } from "./admin.ts";

export const intentIds = ["feedback", "idea", "wish", "question"] as const;
export const standardAccent = "#0b6e75";

export type Fields = {
  title: string; lead: string; accent: string; beam: boolean; logoPosition: "" | "top" | "side"; widgetLogo: boolean;
  tiles: { label: string; question: string }[];
  roles: string; logo: string;
  // The accent that applied before one was taken from a logo, "" if none was.
  beforeLogo: string;
};

export function toFields(doc: DesignDoc): Fields {
  return {
    title: doc.title ?? "", lead: doc.lead ?? "", accent: doc.accent ?? standardAccent, beam: doc.beam ?? false,
    logoPosition: doc.logoPosition ?? "", widgetLogo: doc.widgetLogo ?? false, logo: doc.logo ?? "", beforeLogo: "", roles: doc.roles.join("\n"),
    tiles: intentIds.map((id) => ({ label: doc.intents?.[id]?.label ?? "", question: doc.intents?.[id]?.question ?? "" })),
  };
}

/** Leaves out what is unchanged, so that the widget keeps translating it. */
export function toDoc(f: Fields): DesignDoc {
  const intents = Object.fromEntries(
    intentIds.flatMap((id, i) => {
      const label = f.tiles[i]!.label.trim(), question = f.tiles[i]!.question.trim();
      return label || question ? [[id, { ...(label && { label }), ...(question && { question }) }]] : [];
    }),
  );
  return {
    ...(f.title.trim() && { title: f.title.trim() }),
    ...(f.lead.trim() && { lead: f.lead.trim() }),
    ...(f.accent !== standardAccent && { accent: f.accent }),
    ...(f.beam && { beam: true }),
    ...(f.logoPosition && { logoPosition: f.logoPosition }),
    ...(Object.keys(intents).length && { intents }),
    ...(f.logo && { logo: f.logo }),
    ...(f.widgetLogo && { widgetLogo: true }),
    roles: [...new Set(f.roles.split("\n").map((r) => r.trim()).filter(Boolean))],
  };
}
