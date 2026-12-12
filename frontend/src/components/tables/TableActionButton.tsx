import type { ReactNode } from "react";

interface TableActionButtonProps {
  label: string;
  children: ReactNode;
  onClick: () => void;
  tone?: "default" | "danger";
}

export default function TableActionButton({
  label,
  children,
  onClick,
  tone = "default",
}: TableActionButtonProps) {
  const toneClass =
    tone === "danger"
      ? "hover:bg-error-50 hover:text-error-600 dark:hover:bg-error-500/10"
      : "hover:bg-brand-50 hover:text-brand-600 dark:hover:bg-brand-500/10";

  return (
    <button
      type="button"
      title={label}
      aria-label={label}
      onClick={onClick}
      className={`rounded-lg p-2 text-gray-500 transition dark:text-gray-400 ${toneClass}`}
    >
      {children}
    </button>
  );
}
