import { useRef, useState } from "react";
import { Button, Eyebrow, Heading, PhoneLayout, Text } from "@eventsnap/design-system";
import { devUpload } from "../api/devUpload";

// Placeholder guest page: exercises the same upload path the real guest flow will use.
export function UploadTestPage() {
  const input = useRef<HTMLInputElement>(null);
  const [busy, setBusy] = useState(false);
  const [log, setLog] = useState<string[]>([]);
  const add = (line: string) => setLog((l) => [...l, line]);

  async function onPick(e: React.ChangeEvent<HTMLInputElement>) {
    const file = e.target.files?.[0];
    e.target.value = "";
    if (!file) return;
    setLog([]);
    setBusy(true);
    try {
      const stored = await devUpload(file, add);
      add(`Stored: ${stored.size} bytes, ${stored.contentType}`);
    } catch (err) {
      add(`Error: ${err instanceof Error ? err.message : String(err)}`);
    } finally {
      setBusy(false);
    }
  }

  return (
    <PhoneLayout>
      <div style={{ display: "flex", flexDirection: "column", gap: 8 }}>
        <Eyebrow>Local dev</Eyebrow>
        <Heading level={1}>Test an upload</Heading>
        <Text tone="body">Pick a photo to send it to local storage.</Text>
      </div>
      <input ref={input} type="file" accept="image/*,video/*" onChange={onPick} hidden />
      <Button size="touch" block loading={busy} onClick={() => input.current?.click()}>
        {busy ? "Uploading..." : "Choose a photo"}
      </Button>
      {log.length > 0 && (
        <Text as="div" size="sm" tone="muted" style={{ whiteSpace: "pre-wrap", fontFamily: "ui-monospace, monospace" }}>
          {log.join("\n")}
        </Text>
      )}
    </PhoneLayout>
  );
}
