import type { CSSProperties } from "react";
import { Heading } from "../../atoms/Heading/Heading";
import { Text } from "../../atoms/Text/Text";
import s from "./EventHero.module.css";

export type EventHeroProps = {
  /** The event name, shown as the page's level-1 heading. */
  name: string;
  /** The event date, already formatted for the reader. */
  dateLabel: string;
  /** Optional welcome line from the hosts. */
  welcome?: string;
  /** Cover picture. Without it the hero is filled with the accent colour. */
  coverUrl?: string;
  /** Accessible description of the cover picture. */
  coverAlt: string;
  /** Event accent colour as #RRGGBB. Anything else falls back to the brand colour. */
  accentColor: string;
};

const HEX_COLOR = /^#[0-9a-fA-F]{6}$/;

export function EventHero({ name, dateLabel, welcome, coverUrl, coverAlt, accentColor }: EventHeroProps) {
  const accent = HEX_COLOR.test(accentColor) ? accentColor : undefined;
  return (
    <div
      className={s.root}
      data-accent={accent}
      style={accent ? ({ "--es-event-hero-accent": accent } as CSSProperties) : undefined}
    >
      {coverUrl ? <img className={s.cover} src={coverUrl} alt={coverAlt} /> : null}
      <div className={s.scrim} aria-hidden="true" />
      <div className={s.content}>
        <Text className={s.date} size="sm" weight="medium">
          {dateLabel}
        </Text>
        <Heading level={1} className={s.title}>
          {name}
        </Heading>
        {welcome ? (
          <Text className={s.welcome} size="base">
            {welcome}
          </Text>
        ) : null}
      </div>
    </div>
  );
}
