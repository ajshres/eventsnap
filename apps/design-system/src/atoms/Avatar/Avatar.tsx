import { cx } from "../../internal/cx";
import s from "./Avatar.module.css";

export type AvatarProps = {
  /** The person's name. The first letter is shown and the full name is the accessible label. */
  name: string;
  size?: number;
  className?: string;
};

export function Avatar({ name, size = 36, className }: AvatarProps) {
  const initial = name.trim().charAt(0).toUpperCase() || "?";
  return (
    <span role="img" aria-label={name} className={cx(s.avatar, className)} style={{ width: size, height: size, fontSize: size * 0.42 }}>
      {initial}
    </span>
  );
}
