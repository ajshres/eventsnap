const MB = 1024 * 1024;
const GB = 1024 * MB;
/** Switch to GB at 1000 MB so a value never displays as "1,024.0 MB". */
const GB_THRESHOLD = 1000 * MB;

/** Formats a byte count as MB or GB with one decimal, for example "1.5 MB". */
export function formatBytes(bytes: number, locale?: string): string {
  const fmt = new Intl.NumberFormat(locale, { minimumFractionDigits: 1, maximumFractionDigits: 1 });
  return bytes >= GB_THRESHOLD ? `${fmt.format(bytes / GB)} GB` : `${fmt.format(bytes / MB)} MB`;
}
