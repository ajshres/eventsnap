import { useEffect, useRef } from "react";

export function useNearEnd({
  enabled,
  loading,
  version,
  onNearEnd,
}: {
  enabled: boolean;
  loading: boolean;
  /** Changes whenever a page arrives, so a sentinel still in view is observed afresh. */
  version: number;
  onNearEnd: () => void;
}) {
  const ref = useRef<HTMLDivElement>(null);
  const callback = useRef(onNearEnd);
  callback.current = onNearEnd;

  useEffect(() => {
    const el = ref.current;
    if (!enabled || !el || typeof IntersectionObserver === "undefined") return;
    const observer = new IntersectionObserver(
      (entries) => {
        if (!loading && entries.some((e) => e.isIntersecting)) callback.current();
      },
      { rootMargin: "600px" },
    );
    observer.observe(el);
    return () => observer.disconnect();
  }, [enabled, loading, version]);

  return ref;
}
