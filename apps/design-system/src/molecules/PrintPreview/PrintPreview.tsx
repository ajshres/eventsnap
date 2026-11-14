import { useLayoutEffect, useRef, useState, type ReactNode } from "react";
import styles from "./PrintPreview.module.css";

export interface PrintPreviewProps {
  /** Accessible name of the preview region. */
  label: string;
  /** The print sheet to show; it is scaled down on screen and prints at full size. */
  children: ReactNode;
}

export function PrintPreview({ label, children }: PrintPreviewProps) {
  const regionRef = useRef<HTMLDivElement>(null);
  const sheetRef = useRef<HTMLDivElement>(null);
  const [scale, setScale] = useState(1);
  const [height, setHeight] = useState<number | undefined>(undefined);

  useLayoutEffect(() => {
    const region = regionRef.current;
    const sheet = sheetRef.current;
    if (!region || !sheet) return;
    const measure = () => {
      const natural = sheet.offsetWidth;
      const next = natural > 0 ? Math.min(1, region.clientWidth / natural) : 1;
      setScale(next);
      setHeight(sheet.offsetHeight * next);
    };
    measure();
    if (typeof ResizeObserver === "undefined") return;
    const observer = new ResizeObserver(measure);
    observer.observe(region);
    observer.observe(sheet);
    return () => observer.disconnect();
  }, []);

  return (
    <div
      ref={regionRef}
      role="region"
      aria-label={label}
      className={styles.region}
      data-scale={String(Number(scale.toFixed(4)))}
      style={height === undefined ? undefined : { height: `${height}px` }}
    >
      <div
        ref={sheetRef}
        className={styles.scaled}
        data-print-preview
        style={{ transform: `scale(${scale})` }}
      >
        {children}
      </div>
    </div>
  );
}
