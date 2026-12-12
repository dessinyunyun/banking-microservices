import api from "../../api/client";
import type { ApiResponse, PaginatedResponse } from "../../api/types";
import type { Note, NoteInput } from "./types";
export async function getNotes(page: number, size: number, signal?: AbortSignal): Promise<PaginatedResponse<Note>> {
  const response = await api.get<ApiResponse<Omit<PaginatedResponse<Note>, "totalElements"> & { totalElements: string }>>("/notes", { params: { page, size }, signal });
  return { ...response.data.data, totalElements: Number(response.data.data.totalElements) };
}
export async function getNote(id: string, signal?: AbortSignal) {
  const response = await api.get<ApiResponse<Note>>("/notes/" + encodeURIComponent(id), { signal });
  return response.data.data;
}
export async function createNote(input: NoteInput) {
  const response = await api.post<ApiResponse<Note>>("/notes", input);
  return response.data.data;
}
