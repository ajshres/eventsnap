import { Card } from "../../atoms/Card/Card";
import { useLinkComponent } from "../../atoms/Link/LinkProvider";
import { Text } from "../../atoms/Text/Text";
import s from "./EmptySlotCard.module.css";

export type EmptySlotCardProps = {
  title: string;
  description: string;
  actionLabel: string;
  /** Where the action goes. */
  href: string;
  /** Shows the action as unavailable text instead of a link. */
  disabled?: boolean;
};

/** The dashed card that invites the host to use a free event slot. */
export function EmptySlotCard({ title, description, actionLabel, href, disabled }: EmptySlotCardProps) {
  const Link = useLinkComponent();
  return (
    <Card variant="dashed">
      <Text as="span" size="lg" weight="semibold">{title}</Text>
      <div className={s.description}>
        <Text size="sm" tone="muted">{description}</Text>
      </div>
      {disabled ? (
        <span className={s.action} aria-disabled="true">{actionLabel}</span>
      ) : (
        <Link className={s.action} href={href}>{actionLabel}</Link>
      )}
    </Card>
  );
}
