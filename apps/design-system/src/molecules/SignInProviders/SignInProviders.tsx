import type { ReactNode } from "react";
import { Button } from "../../atoms/Button/Button";
import { Stack } from "../../atoms/Stack/Stack";

export type SignInProvider = "google" | "facebook" | "microsoft";

export type SignInProvidersProps = {
  providers: Array<{ id: SignInProvider; label: string }>;
  onSelect: (id: SignInProvider) => void;
  disabled?: boolean;
};

const logos: Record<SignInProvider, ReactNode> = {
  google: (
    <svg width="20" height="20" viewBox="0 0 24 24" aria-hidden="true">
      <path fill="#4285F4" d="M22 12.2c0-.7-.1-1.4-.2-2H12v3.8h5.6a4.8 4.8 0 0 1-2.1 3.1v2.6h3.4c2-1.8 3.1-4.5 3.1-7.5z" />
      <path fill="#34A853" d="M12 22c2.8 0 5.1-.9 6.8-2.5l-3.4-2.6c-.9.6-2.1 1-3.4 1-2.6 0-4.8-1.8-5.6-4.1H2.9v2.7A10 10 0 0 0 12 22z" />
      <path fill="#FBBC05" d="M6.4 13.8a6 6 0 0 1 0-3.6V7.5H2.9a10 10 0 0 0 0 9z" />
      <path fill="#EA4335" d="M12 6c1.5 0 2.8.5 3.9 1.5l2.9-2.9A10 10 0 0 0 2.9 7.5l3.5 2.7C7.2 7.8 9.4 6 12 6z" />
    </svg>
  ),
  facebook: (
    <svg width="20" height="20" viewBox="0 0 24 24" aria-hidden="true">
      <circle cx="12" cy="12" r="10" fill="#1877F2" />
      <path fill="#FFFFFF" d="M13.5 21v-7h2.3l.4-2.8h-2.7V9.5c0-.8.3-1.4 1.4-1.4h1.4V5.6c-.3 0-1.1-.1-2.1-.1-2.1 0-3.5 1.3-3.5 3.6v2.1H8v2.8h2.3v7z" />
    </svg>
  ),
  microsoft: (
    <svg width="20" height="20" viewBox="0 0 24 24" aria-hidden="true">
      <rect x="2" y="2" width="9.5" height="9.5" fill="#F25022" />
      <rect x="12.5" y="2" width="9.5" height="9.5" fill="#7FBA00" />
      <rect x="2" y="12.5" width="9.5" height="9.5" fill="#00A4EF" />
      <rect x="12.5" y="12.5" width="9.5" height="9.5" fill="#FFB900" />
    </svg>
  ),
};

/** One full-width button per identity provider. */
export function SignInProviders({ providers, onSelect, disabled }: SignInProvidersProps) {
  return (
    <Stack gap="3">
      {providers.map((p) => (
        <Button key={p.id} variant="secondary" size="lg" block disabled={disabled} onClick={() => onSelect(p.id)}>
          {logos[p.id]}
          {p.label}
        </Button>
      ))}
    </Stack>
  );
}
