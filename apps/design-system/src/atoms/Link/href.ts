const UNSAFE_SCHEME = /^(?:javascript|data|vbscript):/i;
const SCHEME = /^[a-z][a-z0-9+.-]*:/i;

/** Drops the ASCII whitespace and control characters that browsers ignore when reading a URL scheme. */
function normalise(to: string): string {
  return Array.from(to)
    .filter((char) => {
      const code = char.charCodeAt(0);
      return code > 0x20 && code !== 0x7f;
    })
    .join("");
}

/** True for absolute URLs (any scheme, such as https:, mailto: or tel:) and protocol-relative `//` URLs. */
export function isExternal(to: string): boolean {
  return to.startsWith("//") || SCHEME.test(normalise(to));
}

/** Returns `#` for script-capable schemes (javascript:, data:, vbscript:); otherwise returns `to` unchanged. */
export function safeHref(to: string): string {
  return UNSAFE_SCHEME.test(normalise(to)) ? "#" : to;
}
