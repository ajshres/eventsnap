import { useMemo, type CSSProperties } from "react";
import QRCode from "qrcode";
import s from "./QrCode.module.css";

export type QrCodeProps = {
  /** The text to encode, usually the guest link. */
  value: string;
  /** Accessible name of the code. */
  label: string;
  /** Draws a border in the event's accent colour around the code. Needs framed. The code itself stays black on white. */
  accentColor?: string;
  /** Wraps the code in a frame that carries the accent. Default false. */
  framed?: boolean;
};

const QUIET_ZONE = 4;

export function QrCode({ value, label, accentColor, framed = false }: QrCodeProps) {
  const { size, path } = useMemo(() => {
    const { modules } = QRCode.create(value, { errorCorrectionLevel: "Q" });
    let d = "";
    for (let y = 0; y < modules.size; y++) {
      for (let x = 0; x < modules.size; x++) {
        if (modules.get(x, y)) d += `M${x + QUIET_ZONE} ${y + QUIET_ZONE}h1v1h-1z`;
      }
    }
    return { size: modules.size + QUIET_ZONE * 2, path: d };
  }, [value]);

  const svg = (
    <svg
      role="img"
      aria-label={label}
      viewBox={`0 0 ${size} ${size}`}
      shapeRendering="crispEdges"
      className={s.svg}
    >
      <rect width={size} height={size} fill="#fff" />
      <path d={path} fill="#000" />
    </svg>
  );
  if (!framed) return svg;
  return (
    <div
      className={s.frame}
      data-accent={accentColor}
      style={accentColor ? ({ "--es-qr-frame-accent": accentColor } as CSSProperties) : undefined}
    >
      {svg}
    </div>
  );
}
