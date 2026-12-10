const MAX_SIZE = 512;

type Source = CanvasImageSource;
type Crop = { sx: number; sy: number; side: number; out: number };

async function encode(source: Source, crop: Crop): Promise<Blob | null> {
  const { sx, sy, side, out } = crop;
  let blob: Blob | null;
  if (typeof OffscreenCanvas !== "undefined") {
    const canvas = new OffscreenCanvas(out, out);
    canvas.getContext("2d")!.drawImage(source, sx, sy, side, side, 0, 0, out, out);
    blob = await canvas.convertToBlob({ type: "image/jpeg", quality: 0.8 });
  } else {
    const canvas = document.createElement("canvas");
    canvas.width = out;
    canvas.height = out;
    canvas.getContext("2d")!.drawImage(source, sx, sy, side, side, 0, 0, out, out);
    blob = await new Promise<Blob | null>((resolve) => canvas.toBlob(resolve, "image/jpeg", 0.8));
  }
  // Safari answers image/png when it cannot encode JPEG.
  return blob && blob.type === "image/jpeg" ? blob : null;
}

async function viaBitmap(file: File): Promise<Blob | null> {
  const probe = await createImageBitmap(file);
  const { width, height } = probe;
  probe.close?.();

  const size = Math.min(MAX_SIZE, width, height);
  const scale = size / Math.min(width, height);
  const bitmap = await createImageBitmap(file, {
    imageOrientation: "from-image",
    resizeWidth: Math.round(width * scale),
    resizeHeight: Math.round(height * scale),
    resizeQuality: "high",
  });
  try {
    return await encode(bitmap, {
      sx: Math.round((bitmap.width - size) / 2),
      sy: Math.round((bitmap.height - size) / 2),
      side: size,
      out: size,
    });
  } finally {
    bitmap.close?.();
  }
}

async function viaImage(file: File): Promise<Blob | null> {
  const url = URL.createObjectURL(file);
  try {
    const img = await new Promise<HTMLImageElement>((resolve, reject) => {
      const el = new Image();
      el.onload = () => resolve(el);
      el.onerror = () => reject(new Error("image decode failed"));
      el.src = url;
    });
    const w = img.naturalWidth;
    const h = img.naturalHeight;
    const side = Math.min(w, h);
    return await encode(img, {
      sx: Math.round((w - side) / 2),
      sy: Math.round((h - side) / 2),
      side,
      out: Math.min(MAX_SIZE, side),
    });
  } finally {
    URL.revokeObjectURL(url);
  }
}

export async function makeThumbnail(file: File): Promise<Blob | null> {
  if (!file.type.startsWith("image/")) return null;
  try {
    return await viaBitmap(file);
  } catch {
    try {
      return await viaImage(file);
    } catch {
      return null;
    }
  }
}
