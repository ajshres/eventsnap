import { afterEach, describe, expect, it, vi } from "vitest";
import { makeThumbnail } from "./makeThumbnail";

type DrawCall = unknown[];

/** Fakes the browser pieces jsdom lacks: createImageBitmap (honours resize options) and a canvas
 *  (OffscreenCanvas and HTMLCanvasElement both record size, drawImage calls and the JPEG request). */
type Fakes = {
  /** "probe": every createImageBitmap call throws; "resize": only calls with resize options throw. */
  bitmapFails?: "probe" | "resize";
  /** The <img> fallback cannot decode (onerror fires, decode() rejects). */
  imageFails?: boolean;
  /** MIME type of the blob the canvas encoder returns (Safari answers image/png for unsupported types). */
  encodedType?: string;
};

function installBrowserFakes(source: { width: number; height: number }, fakes: Fakes = {}) {
  const rec = {
    bitmapCalls: 0,
    imageSrcs: [] as string[],
    drawnImages: [] as unknown[],
    revoked: [] as string[],
    bitmapOptions: undefined as Record<string, unknown> | undefined,
    canvas: { width: 0, height: 0 },
    draws: [] as DrawCall[],
    encode: undefined as { type?: string; quality?: number } | undefined,
  };

  vi.stubGlobal(
    "createImageBitmap",
    vi.fn(async (_src: unknown, options?: { resizeWidth?: number; resizeHeight?: number }) => {
      rec.bitmapCalls++;
      if (fakes.bitmapFails === "probe" || (fakes.bitmapFails === "resize" && options)) {
        throw new Error("createImageBitmap failed");
      }
      rec.bitmapOptions = options as Record<string, unknown> | undefined;
      return {
        width: options?.resizeWidth ?? source.width,
        height: options?.resizeHeight ?? source.height,
        close() {},
      };
    }),
  );

  const ctx = {
    drawImage: (...args: unknown[]) => {
      rec.drawnImages.push(args[0]);
      rec.draws.push(args);
    },
  };
  const jpeg = () => new Blob(["jpeg-bytes"], { type: fakes.encodedType ?? "image/jpeg" });

  vi.stubGlobal("URL", Object.assign(URL, {
    createObjectURL: vi.fn(() => "blob:fake-thumb-source"),
    revokeObjectURL: vi.fn((u: string) => {
      rec.revoked.push(u);
    }),
  }));
  class FakeImage {
    naturalWidth = source.width;
    naturalHeight = source.height;
    width = source.width;
    height = source.height;
    onload: (() => void) | null = null;
    onerror: (() => void) | null = null;
    private _src = "";
    set src(v: string) {
      this._src = v;
      rec.imageSrcs.push(v);
      setTimeout(() => (fakes.imageFails ? this.onerror?.() : this.onload?.()), 0);
    }
    get src() {
      return this._src;
    }
    decode() {
      return fakes.imageFails ? Promise.reject(new Error("decode failed")) : Promise.resolve();
    }
  }
  vi.stubGlobal("Image", FakeImage);
  const realCreateElement = document.createElement.bind(document);
  vi.spyOn(document, "createElement").mockImplementation(((tag: string, o?: ElementCreationOptions) =>
    tag === "img" ? new FakeImage() : realCreateElement(tag, o)) as typeof document.createElement);

  class FakeOffscreenCanvas {
    constructor(w: number, h: number) {
      rec.canvas = { width: w, height: h };
    }
    getContext() {
      return ctx;
    }
    async convertToBlob(opts?: { type?: string; quality?: number }) {
      rec.encode = opts;
      return jpeg();
    }
  }
  vi.stubGlobal("OffscreenCanvas", FakeOffscreenCanvas);

  vi.spyOn(HTMLCanvasElement.prototype, "getContext").mockImplementation(function (this: HTMLCanvasElement) {
    rec.canvas = { width: this.width, height: this.height };
    return ctx as unknown as CanvasRenderingContext2D;
  } as never);
  vi.spyOn(HTMLCanvasElement.prototype, "toBlob").mockImplementation(function (
    this: HTMLCanvasElement,
    cb: BlobCallback,
    type?: string,
    quality?: number,
  ) {
    rec.canvas = { width: this.width, height: this.height };
    rec.encode = { type, quality };
    cb(jpeg());
  });

  return rec;
}

afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

describe("makeThumbnail", () => {
  it("turns a wide 4000x2000 photo into a 512x512 JPEG cut from the centre square", async () => {
    const rec = installBrowserFakes({ width: 4000, height: 2000 });
    const file = new File(["x"], "wide.jpg", { type: "image/jpeg" });

    const blob = await makeThumbnail(file);

    expect(blob).not.toBeNull();
    expect(blob!.type).toBe("image/jpeg");
    expect(rec.bitmapOptions).toMatchObject({
      imageOrientation: "from-image",
      resizeWidth: 1024,
      resizeHeight: 512,
      resizeQuality: "high",
    });
    expect(rec.canvas).toEqual({ width: 512, height: 512 });
    // centred square of the 1024x512 bitmap, drawn onto the full 512x512 canvas
    expect(rec.draws).toHaveLength(1);
    expect(rec.draws[0].slice(1)).toEqual([256, 0, 512, 512, 0, 0, 512, 512]);
    expect(rec.encode).toMatchObject({ type: "image/jpeg", quality: 0.8 });
  });
  // crop = [sx, sy, side] on the bitmap the canvas receives; canvas = output side
  it.each([
    { name: "tall 2000x4000", w: 2000, h: 4000, bitmap: [512, 1024], crop: [0, 256, 512], side: 512 },
    { name: "square 1024x1024", w: 1024, h: 1024, bitmap: [512, 512], crop: [0, 0, 512], side: 512 },
  ])("shrinks a $name photo so the short side is 512 and cuts the centred square", async ({ w, h, bitmap, crop, side }) => {
    const rec = installBrowserFakes({ width: w, height: h });

    const blob = await makeThumbnail(new File(["x"], "p.jpg", { type: "image/jpeg" }));

    expect(blob?.type).toBe("image/jpeg");
    expect(rec.bitmapOptions).toMatchObject({ resizeWidth: bitmap[0], resizeHeight: bitmap[1] });
    expect(rec.canvas).toEqual({ width: side, height: side });
    expect(rec.draws).toHaveLength(1);
    expect(rec.draws[0].slice(1)).toEqual([crop[0], crop[1], crop[2], crop[2], 0, 0, side, side]);
  });

  it.each([
    { name: "300x200", w: 300, h: 200, crop: [50, 0, 200] },
    { name: "200x300", w: 200, h: 300, crop: [0, 50, 200] },
  ])("never enlarges a small $name photo: cuts a square at the short side, not 512", async ({ w, h, crop }) => {
    const rec = installBrowserFakes({ width: w, height: h });

    const blob = await makeThumbnail(new File(["x"], "small.jpg", { type: "image/jpeg" }));

    expect(blob?.type).toBe("image/jpeg");
    const opts = rec.bitmapOptions as { resizeWidth?: number; resizeHeight?: number } | undefined;
    expect(opts?.resizeWidth ?? w).toBeLessThanOrEqual(w);
    expect(opts?.resizeHeight ?? h).toBeLessThanOrEqual(h);
    expect(rec.canvas).toEqual({ width: 200, height: 200 });
    expect(rec.draws).toHaveLength(1);
    expect(rec.draws[0].slice(1)).toEqual([crop[0], crop[1], 200, 200, 0, 0, 200, 200]);
  });

  it.each([
    { name: "the size probe", fails: "probe" as const },
    { name: "the resize", fails: "resize" as const },
  ])("falls back to an <img> decode when createImageBitmap fails at $name, with the same centred crop", async ({ fails }) => {
    const rec = installBrowserFakes({ width: 4000, height: 2000 }, { bitmapFails: fails });

    const blob = await makeThumbnail(new File(["x"], "wide.jpg", { type: "image/jpeg" }));

    expect(blob?.type).toBe("image/jpeg");
    expect(rec.imageSrcs).toEqual(["blob:fake-thumb-source"]);
    expect(rec.canvas).toEqual({ width: 512, height: 512 });
    // centred 2000x2000 square of the 4000x2000 original, scaled onto the 512x512 canvas
    expect(rec.draws).toHaveLength(1);
    expect(rec.draws[0].slice(1)).toEqual([1000, 0, 2000, 2000, 0, 0, 512, 512]);
    expect(rec.encode).toMatchObject({ type: "image/jpeg", quality: 0.8 });
    expect(rec.revoked).toEqual(["blob:fake-thumb-source"]);
  });

  it.each([{ type: "video/mp4" }, { type: "application/pdf" }])(
    "returns null for a $type file without trying to decode it",
    async ({ type }) => {
      const rec = installBrowserFakes({ width: 4000, height: 2000 });

      const blob = await makeThumbnail(new File(["x"], "clip", { type }));

      expect(blob).toBeNull();
      expect(rec.bitmapCalls).toBe(0);
      expect(rec.draws).toHaveLength(0);
    },
  );

  it("returns null when neither createImageBitmap nor the <img> fallback can decode the file", async () => {
    const rec = installBrowserFakes({ width: 4000, height: 2000 }, { bitmapFails: "probe", imageFails: true });

    const blob = await makeThumbnail(new File(["x"], "broken.jpg", { type: "image/jpeg" }));

    expect(blob).toBeNull();
    expect(rec.draws).toHaveLength(0);
  });

  it("returns null when the encoder answers with a PNG instead of a JPEG (Safari fallback)", async () => {
    installBrowserFakes({ width: 4000, height: 2000 }, { encodedType: "image/png" });

    const blob = await makeThumbnail(new File(["x"], "wide.jpg", { type: "image/jpeg" }));

    expect(blob).toBeNull();
  });

  it("only crops, without scaling, when the short side is exactly 512", async () => {
    const rec = installBrowserFakes({ width: 1024, height: 512 });

    const blob = await makeThumbnail(new File(["x"], "p.jpg", { type: "image/jpeg" }));

    expect(blob?.type).toBe("image/jpeg");
    const opts = rec.bitmapOptions as { resizeWidth?: number; resizeHeight?: number } | undefined;
    expect(opts?.resizeWidth ?? 1024).toBe(1024);
    expect(opts?.resizeHeight ?? 512).toBe(512);
    expect(rec.canvas).toEqual({ width: 512, height: 512 });
    expect(rec.draws[0].slice(1)).toEqual([256, 0, 512, 512, 0, 0, 512, 512]);
  });
});
