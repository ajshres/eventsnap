import type { ReactNode } from "react";
import { Select } from "../../atoms/Select/Select";
import { Thumbnail } from "../../molecules/Thumbnail/Thumbnail";
import s from "./GalleryGrid.module.css";

export type GalleryFilter = "all" | "photo" | "video";

export type GalleryItem = {
  id: string;
  src: string;
  alt: string;
  kind: "photo" | "video";
  durationLabel?: string;
  hidden?: boolean;
};

export type GalleryGridProps = {
  items: GalleryItem[];
  filter: GalleryFilter;
  onFilterChange: (filter: GalleryFilter) => void;
  labels: {
    filter: string;
    all: string;
    photos: string;
    videos: string;
    empty: string;
    select: (item: GalleryItem) => string;
    hidden: string;
  };
  selectedIds: Set<string>;
  onSelectedChange: (id: string, selected: boolean) => void;
  /** Header actions, e.g. a Download all button. */
  actions?: ReactNode;
};

/** A filterable, responsive grid of selectable thumbnails. */
export function GalleryGrid({ items, filter, onFilterChange, labels, selectedIds, onSelectedChange, actions }: GalleryGridProps) {
  const shown = filter === "all" ? items : items.filter((i) => i.kind === filter);
  return (
    <div className={s.root}>
      <div className={s.header}>
        <div className={s.filter}>
          <Select
            aria-label={labels.filter}
            value={filter}
            onChange={(v) => onFilterChange(v as GalleryFilter)}
            options={[
              { value: "all", label: labels.all },
              { value: "photo", label: labels.photos },
              { value: "video", label: labels.videos },
            ]}
          />
        </div>
        {actions ? <div className={s.actions}>{actions}</div> : null}
      </div>
      {shown.length === 0 ? (
        <p className={s.empty}>{labels.empty}</p>
      ) : (
        <ul className={s.grid}>
          {shown.map((item) => (
            <li key={item.id} className={s.cell}>
              <Thumbnail
                src={item.src}
                alt={item.alt}
                kind={item.kind}
                durationLabel={item.durationLabel}
                selected={selectedIds.has(item.id)}
                onSelectedChange={(sel) => onSelectedChange(item.id, sel)}
                selectLabel={labels.select(item)}
                hidden={item.hidden}
                hiddenLabel={labels.hidden}
              />
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
