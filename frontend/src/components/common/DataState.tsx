import Alert from "../ui/alert/Alert";
import Button from "../ui/button/Button";

interface DataStateProps {
  type: "loading" | "empty" | "error";
  message: string;
  title?: string;
  actionLabel?: string;
  onAction?: () => void;
}

export default function DataState({
  type,
  message,
  title,
  actionLabel,
  onAction,
}: DataStateProps) {
  if (type === "error") {
    return (
      <div className="space-y-4">
        <Alert variant="error" title={title ?? "Unable to load data"} message={message} />
        {actionLabel && onAction && (
          <div className="flex justify-end">
            <Button size="sm" variant="outline" onClick={onAction}>
              {actionLabel}
            </Button>
          </div>
        )}
      </div>
    );
  }

  return (
    <div className="rounded-xl border border-gray-200 bg-white p-8 text-center text-sm text-gray-500 dark:border-gray-800 dark:bg-white/[0.03] dark:text-gray-400">
      {message}
    </div>
  );
}
