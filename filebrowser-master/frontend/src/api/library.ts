import { encodePath } from "@/utils/url";
import { fetchJSON, fetchURL } from "./utils";

/** Item devolvido pelas vistas "Recentes" e "Com estrela". */
export interface LibraryFile {
  path: string;
  name: string;
  size: number;
  modified: string;
  isDir: boolean;
  type: string;
  starred: boolean;
}

/** Item guardado no "Lixo". */
export interface TrashItem {
  id: string;
  originalPath: string;
  name: string;
  isDir: boolean;
  size: number;
  deletedAt: number;
}

export async function recent(limit = 50) {
  return fetchJSON<LibraryFile[]>(`/api/recent?limit=${limit}`);
}

export async function starred() {
  return fetchJSON<LibraryFile[]>("/api/starred");
}

export async function star(path: string) {
  await fetchURL(`/api/starred${encodePath(path)}`, { method: "POST" });
}

export async function unstar(path: string) {
  await fetchURL(`/api/starred${encodePath(path)}`, { method: "DELETE" });
}

export async function trash() {
  return fetchJSON<TrashItem[]>("/api/trash");
}

export async function restore(id: string) {
  return fetchJSON<{ path: string }>(`/api/trash/${id}/restore`, {
    method: "POST",
  });
}

export async function purge(id: string) {
  await fetchURL(`/api/trash/${id}`, { method: "DELETE" });
}

export async function emptyTrash() {
  await fetchURL("/api/trash", { method: "DELETE" });
}

/** Cartão de "Acesso rápido": pasta com ficheiros modificados recentemente. */
export interface QuickFolder {
  path: string;
  name: string;
  files: number;
  size: number;
  modified: string;
}

export async function quickAccess(limit = 4) {
  return fetchJSON<QuickFolder[]>(`/api/quick-access?limit=${limit}`);
}
