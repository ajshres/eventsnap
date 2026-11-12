import s from "./Avatar.module.css";

export type AvatarProps = {
  /** The person's name. The first letter is shown and the full name is the accessible label. */
  name: string;
  /** sm: 28px, md: 36px, lg: 64px. Default md. */
  size?: "sm" | "md" | "lg";
};

export function Avatar({ name, size = "md" }: AvatarProps) {
  const initial = name.trim().charAt(0).toUpperCase() || "?";
  return (
    <span role="img" aria-label={name} className={s.avatar} data-size={size}>
      {initial}
    </span>
  );
}
