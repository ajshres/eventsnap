import { useState } from "react";
import { useTranslation } from "react-i18next";
import { Button, ConfirmDialog, GalleryGrid, NoticePanel, Text, type GalleryFilter, type GalleryItem } from "@eventsnap/design-system";
import { useDeleteUpload, useEventUploads, useSetUploadHidden, useUploadDownload } from "../api/uploads";
import { useZipDownload } from "../api/zip";
import { useNearEnd } from "./useNearEnd";
import s from "./EventGallery.module.css";

export function EventGallery({ eventId }: { eventId: string }) {
  const { t } = useTranslation();
  const [filter, setFilter] = useState<GalleryFilter>("all");
  const [selected, setSelected] = useState<Set<string>>(new Set());
  const [confirmOpen, setConfirmOpen] = useState(false);
  const uploads = useEventUploads(eventId, filter);
  const setHidden = useSetUploadHidden(eventId);
  const del = useDeleteUpload(eventId);
  const download = useUploadDownload(eventId);

  const zip = useZipDownload(eventId);
  const sentinelRef = useNearEnd({
    enabled: uploads.hasNextPage && !uploads.isFetchNextPageError,
    loading: uploads.isFetchingNextPage,
    version: uploads.data?.pages.length ?? 0,
    onNearEnd: () => void uploads.fetchNextPage(),
  });

  const all = uploads.data?.pages.flatMap((p) => p.items) ?? [];
  const items: GalleryItem[] = all.map((u) => ({
    id: u.id,
    src: u.thumbUrl,
    kind: u.kind,
    hidden: u.hidden,
    alt: t(u.kind === "video" ? "gallery.altVideo" : "gallery.altPhoto"),
  }));
  const chosen = all.filter((u) => selected.has(u.id));
  const allHidden = chosen.length > 0 && chosen.every((u) => u.hidden);

  const allSelected = all.length > 0 && all.every((u) => selected.has(u.id));
  const toggleAll = () =>
    setSelected((prev) => {
      const next = new Set(prev);
      for (const u of all) {
        if (allSelected) next.delete(u.id);
        else next.add(u.id);
      }
      return next;
    });

  const toggle = (id: string, on: boolean) =>
    setSelected((prev) => {
      const next = new Set(prev);
      if (on) next.add(id);
      else next.delete(id);
      return next;
    });

  const applyHidden = async () => {
    const hidden = !allHidden;
    await Promise.all(chosen.map((u) => setHidden.mutateAsync({ uploadId: u.id, hidden })));
    setSelected(new Set());
  };
  const confirmDelete = async () => {
    setConfirmOpen(false);
    await Promise.all(chosen.map((u) => del.mutateAsync(u.id)));
    setSelected(new Set());
  };

  return (
    <section className={s.root} aria-labelledby="event-gallery-title">
      <h2 id="event-gallery-title" className={s.title}>
        {t("gallery.title")}
      </h2>
      <GalleryGrid
        items={items}
        filter={filter}
        onFilterChange={setFilter}
        labels={{
          filter: t("gallery.filter"),
          all: t("gallery.all"),
          photos: t("gallery.photos"),
          videos: t("gallery.videos"),
          empty: t("gallery.empty"),
          select: () => t("gallery.select"),
          hidden: t("gallery.hidden"),
        }}
        selectedIds={selected}
        onSelectedChange={toggle}
        actions={
          <div className={s.actions}>
            <div className={s.toggle}>
              <Button variant="secondary" block disabled={all.length === 0} onClick={toggleAll}>
                {allSelected ? t("gallery.selectNone") : t("gallery.selectAll")}
              </Button>
            </div>
            <Button variant="primary" disabled={items.length === 0} loading={zip.state.kind === "preparing"} onClick={() => zip.start()}>
              {t("gallery.downloadAll")}
            </Button>
          </div>
        }
      />
      {zip.state.kind === "preparing" && (
        <div className={s.more}>
          <Text size="sm">{t("gallery.zip.preparing", { count: zip.state.fileCount })}</Text>
        </div>
      )}
      {zip.state.kind === "failed" && (
        <NoticePanel
          tone="warning"
          title={t("gallery.zip.failedTitle")}
          action={
            <Button variant="secondary" onClick={() => zip.retry()}>
              {t("gallery.zip.retry")}
            </Button>
          }
        >
          {t("gallery.zip.failed")}
        </NoticePanel>
      )}
      {chosen.length > 0 && (
        <div className={s.bar}>
          <Text size="sm">{t("gallery.selected", { count: chosen.length })}</Text>
          <div className={s.barActions}>
            <Button variant="secondary" loading={setHidden.isPending} onClick={() => void applyHidden()}>
              {allHidden ? t("gallery.unhide") : t("gallery.hide")}
            </Button>
            {chosen.length >= 2 && (
              <Button
                variant="secondary"
                loading={zip.state.kind === "preparing"}
                onClick={() => zip.start(chosen.map((u) => u.id))}
              >
                {t("gallery.downloadSelected", { count: chosen.length })}
              </Button>
            )}
            {chosen.length === 1 && (
              <Button variant="secondary" onClick={() => download.mutate(chosen[0]!.id)}>
                {t("gallery.download")}
              </Button>
            )}
            <Button variant="danger" onClick={() => setConfirmOpen(true)}>
              {t("gallery.delete")}
            </Button>
          </div>
        </div>
      )}
      {uploads.hasNextPage && <div ref={sentinelRef} className={s.sentinel} aria-hidden="true" />}
      {uploads.hasNextPage && (
        <div className={s.more}>
          <Button variant="secondary" loading={uploads.isFetchingNextPage} onClick={() => void uploads.fetchNextPage()}>
            {t("gallery.loadMore")}
          </Button>
        </div>
      )}
      <ConfirmDialog
        open={confirmOpen}
        tone="danger"
        title={t("gallery.deleteTitle")}
        body={t("gallery.deleteBody", { count: chosen.length })}
        confirmLabel={t("gallery.delete")}
        cancelLabel={t("gallery.cancel")}
        onCancel={() => setConfirmOpen(false)}
        onConfirm={() => void confirmDelete()}
      />
    </section>
  );
}
