import { colours } from "./check.ts";

const types = ["image/svg+xml", "image/png", "image/webp"];

// Reads a chosen file in the browser. It is only ever shown through <img>,
// where scripts inside an SVG do not run. The server has to check it again.
export async function readLogo(file: File): Promise<{ url: string; colours: string[] }> {
  if (!types.includes(file.type) || file.size > 512 * 1024) throw new Error("not usable");
  const url = await new Promise<string>((done, fail) => {
    const reader = new FileReader();
    reader.onload = () => done(reader.result as string);
    reader.onerror = () => fail(reader.error);
    reader.readAsDataURL(file);
  });
  const image = new Image();
  image.src = url;
  await image.decode();
  const canvas = document.createElement("canvas");
  canvas.width = canvas.height = 64;
  const context = canvas.getContext("2d", { willReadFrequently: true })!;
  context.drawImage(image, 0, 0, 64, 64);
  return { url, colours: colours(context.getImageData(0, 0, 64, 64).data) };
}
