import type { ReactNode } from "react";
import { Heading } from "../../atoms/Heading/Heading";
import { Text } from "../../atoms/Text/Text";
import s from "./NoticePanel.module.css";

export type NoticePanelProps = {
  /** info: neutral news. warning: a limit was reached. closed: the event cannot take uploads. */
  tone: "info" | "warning" | "closed";
  /** Short heading, rendered as a level 2 heading. */
  title: ReactNode;
  /** Explanation under the title. */
  children: ReactNode;
  /** Optional call to action, usually a Button. */
  action?: ReactNode;
};

/** A boxed message for a state the guest or host cannot act past. Announced to screen readers as a status. */
export function NoticePanel({ tone, title, children, action }: NoticePanelProps) {
  return (
    <section role="status" data-tone={tone} className={s.panel}>
      <Heading level={2} size="h3" className={s.title}>
        {title}
      </Heading>
      <Text tone="body">{children}</Text>
      {action ? <div className={s.action}>{action}</div> : null}
    </section>
  );
}
