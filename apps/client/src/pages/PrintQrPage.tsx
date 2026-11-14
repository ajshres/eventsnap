import { useState, type ComponentProps } from "react";
import { useTranslation } from "react-i18next";
import { useParams } from "react-router";
import {
  Button,
  ButtonLink,
  Heading,
  NoticePanel,
  OptionCardGroup,
  PrintCard,
  PrintCardSheet,
  PrintPreview,
  PrintSign,
  PrintStickers,
  Stack,
  Text,
  TextLink,
} from "@eventsnap/design-system";
import { useEvent } from "../api/events";
import s from "./PrintQrPage.module.css";
import { defaultPaper, PRINT_PAPERS, type Layout, type Paper } from "./printPapers";

type CardPaper = ComponentProps<typeof PrintCard>["paper"];
type SheetPaper = ComponentProps<typeof PrintStickers>["paper"];
type SignPaper = ComponentProps<typeof PrintSign>["paper"];

export function PrintQrPage() {
  const { t, i18n } = useTranslation();
  const { id = "" } = useParams();
  const event = useEvent(id);
  const [layout, setLayout] = useState<Layout>("sheet");
  const [chosen, setChosen] = useState<Paper | null>(null);
  const paper = chosen ?? defaultPaper(layout, navigator.language);

  const back = <TextLink href={`/events/${id}`}>{t("print.back")}</TextLink>;

  if (event.isPending) {
    return (
      <div className={s.page}>
        <Text tone="muted">{t("event.loading")}</Text>
      </div>
    );
  }
  if (event.isError) {
    return (
      <div className={s.page}>
        <Stack gap="3">
          <Text tone="danger">{t("event.loadError")}</Text>
          {back}
        </Stack>
      </div>
    );
  }

  const e = event.data;
  const date = new Intl.DateTimeFormat(i18n.language, { dateStyle: "medium", timeZone: "UTC" }).format(new Date(e.eventDate));
  const common = {
    qrValue: e.guestUrl,
    qrLabel: t("event.qrAlt", { name: e.name }),
    headline: t("print.headline"),
    shortUrl: e.guestUrl.replace(/^[a-z][a-z0-9+.-]*:\/\//i, ""),
    accentColor: e.accentColor,
  };
  const card = { ...common, eventLine: `${e.name} · ${date}`, instruction: t("print.instruction") };

  return (
    <div className={s.page}>
      <Stack gap="5">
        {back}
        <div className={s.header}>
          <Heading level={1}>{t("print.title")}</Heading>
          <Text tone="muted">{e.name}</Text>
        </div>
        <div className={s.body}>
          <div className={s.controls}>
            <Stack gap="4">
              <OptionCardGroup
                legend={t("print.layout")}
                name="print-layout"
                value={layout}
                onChange={(v) => {
                  const next = v as Layout;
                  setLayout(next);
                  if (!PRINT_PAPERS[next].options.some((o) => o.value === paper)) setChosen(null);
                }}
                options={[
                  { value: "card", title: t("print.card"), description: t("print.cardHint") },
                  { value: "sheet", title: t("print.sheet"), description: t("print.sheetHint") },
                  { value: "sign", title: t("print.sign"), description: t("print.signHint") },
                  { value: "stickers", title: t("print.stickers"), description: t("print.stickersHint") },
                ]}
              />
              <OptionCardGroup
                legend={t("print.paper")}
                name="print-paper"
                value={paper}
                onChange={(v) => setChosen(v as Paper)}
                options={PRINT_PAPERS[layout].options.map((o) => ({ value: o.value, title: t(o.title), description: t(o.hint) }))}
              />
              <Button variant="primary" onClick={() => window.print()}>
                {t("print.print")}
              </Button>
              <ButtonLink to={e.guestUrl} variant="secondary" target="_blank" rel="noopener">
                {t("print.test")}
              </ButtonLink>
              <NoticePanel tone="info" title={t("print.tipTitle")}>
                {t("print.tip")}
              </NoticePanel>
            </Stack>
          </div>
          <div className={s.preview}>
            <PrintPreview label={t("print.preview")}>
              {layout === "card" && <PrintCard {...card} paper={paper as CardPaper} />}
              {layout === "sheet" && <PrintCardSheet {...card} paper={paper as SheetPaper} />}
              {layout === "sign" && <PrintSign {...card} paper={paper as SignPaper} />}
              {layout === "stickers" && <PrintStickers {...common} paper={paper as SheetPaper} />}
            </PrintPreview>
          </div>
        </div>
      </Stack>
    </div>
  );
}
