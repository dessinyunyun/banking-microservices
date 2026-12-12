import axios from "axios";

import type { ApiErrorResponse } from "./types";

export interface NormalizedApiError {
  status?: number;
  code?: string;
  message: string;
  fieldErrors: Record<string, string>;
}

function normalizeFieldName(field: string) {
  return field.charAt(0).toLowerCase() + field.slice(1);
}

export function normalizeApiError(error: unknown): NormalizedApiError {
  if (axios.isAxiosError<ApiErrorResponse>(error)) {
    const response = error.response?.data;
    const fieldErrors = Object.fromEntries(
      (response?.errors ?? []).map((item) => [
        normalizeFieldName(item.field),
        item.message,
      ]),
    );

    return {
      status: error.response?.status,
      code: response?.code,
      message:
        response?.message ??
        (error.response?.status === 403
          ? "You do not have permission to perform this action."
          :
        (error.response
          ? "The request could not be completed."
          : "Unable to connect to the server.")),
      fieldErrors,
    };
  }

  if (error instanceof Error) {
    return { message: error.message, fieldErrors: {} };
  }

  return {
    message: "An unexpected error occurred. Please try again.",
    fieldErrors: {},
  };
}

export function getErrorMessage(error: unknown): string {
  return normalizeApiError(error).message;
}
