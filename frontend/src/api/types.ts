export interface ApiValidationError {
  field: string;
  tag: string;
  value?: unknown;
  param?: string;
  message: string;
}

export interface ApiResponse<T> {
  code: string;
  message: string;
  errors?: ApiValidationError[];
  data: T;
  timestamp: string;
}

export interface ApiErrorResponse {
  code: string;
  message: string;
  errors?: ApiValidationError[];
  data?: null;
  timestamp: string;
}

export interface PaginatedResponse<T> {
  contents: T[];
  totalElements: number;
  pageNumber: number;
  size: number;
  totalPages: number;
}

export type SortDirection = "asc" | "desc";

export interface BaseEntity {
  id: string;
  createdBy: string | null;
  createdAt: string;
  updatedBy: string | null;
  updatedAt: string | null;
  deletedBy: string | null;
  deletedAt: string | null;
}
