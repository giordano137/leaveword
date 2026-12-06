// The recovery codes as a text file, for a password manager or a safe place.
export function codesFile(codes: string[], origin: string, email: string, date: Date): { name: string; text: string } {
  const day = date.toISOString().slice(0, 10);
  const host = new URL(origin).host;
  return {
    name: `leaveword-recovery-codes-${host.replace(/[^a-z0-9.-]/gi, "-")}-${day}.txt`,
    text: ["leaveword recovery codes", origin, ...(email ? [email] : []), day, "", "Each code works once.", "", ...codes, ""].join("\n"),
  };
}
