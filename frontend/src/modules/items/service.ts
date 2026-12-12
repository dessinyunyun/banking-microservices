import api from "../../api/client";
import type { ApiResponse, PaginatedResponse } from "../../api/types";
import type { Item, ItemInput } from "./types";
export async function getItems(page: number, size: number, signal?: AbortSignal): Promise<PaginatedResponse<Item>> {
  const response = await api.get<ApiResponse<PaginatedResponse<Item>>>("/items", { params: { page, size }, signal });
  return response.data.data;
}
export async function getItem(id: string, signal?: AbortSignal) {
  const response = await api.get<ApiResponse<Item>>("/items/" + encodeURIComponent(id), { signal });
  return response.data.data;
}
export async function createItem(input: ItemInput) {
  const response = await api.post<ApiResponse<Item>>("/items", input);
  return response.data.data;
}
