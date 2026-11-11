import type { CSSProperties, ReactNode } from "react";
import { Badge, type BadgeProps } from "../../atoms/Badge/Badge";
import { Card } from "../../atoms/Card/Card";
import { useLinkComponent } from "../../atoms/Link/LinkProvider";
import { Heading } from "../../atoms/Heading/Heading";
import { Text } from "../../atoms/Text/Text";
import { Stat } from "../../molecules/Stat/Stat";
import s from "./EventCard.module.css";

export type EventStatus = "draft" | "open" | "closed" | "expired";

export type EventCardProps = {
  name: string;
  /** Already formatted date, for example "12 Dec 2026". */
  dateLabel: string;
  status: EventStatus;
  /** Translated status text. */
  statusLabel: string;
  /** The host's chosen event colour, as a CSS colour. Drawn as the card's accent band. */
  accentColor: string;
  stats: Array<{ label: ReactNode; value: ReactNode }>;
  /** Where the whole card links to. */
  href: string;
  /** Cover photo. Decorative; the event name already describes the card. */
  thumbnailUrl?: string;
};

const tone: Record<EventStatus, NonNullable<BadgeProps["tone"]>> = {
  open: "success",
  draft: "neutral",
  closed: "warning",
  expired: "danger",
};

/** A dashboard card for one event. The whole card is a single link. */
export function EventCard({ name, dateLabel, status, statusLabel, accentColor, stats, href, thumbnailUrl }: EventCardProps) {
  const Link = useLinkComponent();
  return (
    <Link
      className={s.link}
      href={href}
      data-status={status}
      style={{ "--event-accent": accentColor } as CSSProperties}
    >
      <Card>
        <span className={s.band} aria-hidden="true" />
        <div className={s.head}>
          <div className={s.thumb} aria-hidden="true">
            {thumbnailUrl ? <img className={s.image} src={thumbnailUrl} alt="" /> : null}
          </div>
          <div className={s.title}>
            <Heading level={2} size="h4">{name}</Heading>
            <Text as="span" size="sm" tone="muted">{dateLabel}</Text>
          </div>
          <Badge tone={tone[status]}>{statusLabel}</Badge>
        </div>
        <div className={s.stats}>
          {stats.map((st, i) => (
            <Stat key={i} value={st.value} label={st.label} />
          ))}
        </div>
      </Card>
    </Link>
  );
}
