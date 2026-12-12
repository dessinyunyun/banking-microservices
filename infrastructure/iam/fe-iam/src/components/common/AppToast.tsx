import {
  CheckCircleIcon,
  ExclamationCircleIcon,
  ExclamationTriangleIcon,
  InformationCircleIcon,
  XMarkIcon,
} from "@heroicons/react/24/outline";
import { toast } from "sonner";

interface Props {
  title: string;
  message: string;
  variant?: "success" | "error" | "warning" | "info";
}

export const AppToast = ({ title, message, variant = "info" }: Props) => {
  const config = {
    success: {
      icon: CheckCircleIcon,
      bg: "bg-success-50 dark:bg-success-500/15",
      text: "text-success-600 dark:text-success-400",
    },
    error: {
      icon: ExclamationCircleIcon,
      bg: "bg-error-50 dark:bg-error-500/15",
      text: "text-error-600 dark:text-error-400",
    },
    warning: {
      icon: ExclamationTriangleIcon,
      bg: "bg-warning-50 dark:bg-warning-500/15",
      text: "text-warning-600 dark:text-warning-400",
    },
    info: {
      icon: InformationCircleIcon,
      bg: "bg-brand-50 dark:bg-brand-500/15",
      text: "text-brand-600 dark:text-brand-400",
    },
  };

  const current = config[variant];
  const Icon = current.icon;

  return (
    <div className="w-[360px] rounded-xl border border-gray-200 bg-white p-4 shadow-theme-lg dark:border-gray-800 dark:bg-gray-900">
      <div className="flex items-start gap-3">
        <div
          className={`flex h-10 w-10 shrink-0 items-center justify-center rounded-full ${current.bg}`}
        >
          <Icon className={`h-5 w-5 ${current.text}`} />
        </div>

        <div className="flex-1">
          <h5 className="text-sm font-semibold text-gray-800 dark:text-white">
            {title}
          </h5>

          <p className="mt-1 text-sm text-gray-500 dark:text-gray-400">
            {message}
          </p>
        </div>

        <button
          onClick={() => toast.dismiss()}
          className="rounded p-1 transition hover:bg-gray-100 dark:hover:bg-gray-800"
        >
          <XMarkIcon className="h-4 w-4 text-gray-400" />
        </button>
      </div>
    </div>
  );
};
