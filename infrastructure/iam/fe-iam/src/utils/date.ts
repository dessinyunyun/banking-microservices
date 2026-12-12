import { appConfig } from "../config/app";

export const APP_TIME_ZONE = appConfig.presentation.timeZone;

const dateTimeFormatter = new Intl.DateTimeFormat(
  appConfig.presentation.locale,
  {
    day: "2-digit",
    month: "short",
    year: "numeric",
    hour: "2-digit",
    minute: "2-digit",
    hour12: false,
    timeZone: APP_TIME_ZONE,
    timeZoneName: "short",
  },
);

export function formatDateTime(value: string | null): string {
  if (!value) return "-";

  const date = new Date(value);

  if (Number.isNaN(date.getTime())) return "-";

  return dateTimeFormatter.format(date);
}
