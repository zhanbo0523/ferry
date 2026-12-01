import type {
  AccessInfo,
  ApiError,
  Device,
  FileList,
  LocalDirList,
  Session,
  TransferRecord,
} from "./types";

async function request<T>(input: RequestInfo, init?: RequestInit): Promise<T> {
  const res = await fetch(input, { ...init, credentials: "same-origin" });
  const text = await res.text();
  let data: unknown = null;
  if (text) {
    try {
      data = JSON.parse(text);
    } catch {
      data = { error: "invalid_response", message: text };
    }
  }
  if (!res.ok) {
    const err = (data || {}) as ApiError;
    const error = new Error(err.message || err.error || res.statusText) as Error & ApiError;
    error.error = err.error || "request_failed";
    error.message = err.message || error.message;
    throw error;
  }
  return data as T;
}

export const api = {
  session: () => request<Session>("/api/session"),

  register: (name: string) =>
    request<Device>("/api/devices", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ name }),
    }),

  listFiles: (path: string) =>
    request<FileList>(`/api/files?path=${encodeURIComponent(path)}`),

  downloadUrl: (path: string) =>
    `/api/files/download?path=${encodeURIComponent(path)}`,

  upload: async (dir: string, files: File[]) => {
    const list = files;
    const form = new FormData();
    for (const f of list) {
      form.append("file", f, f.name);
    }
    return request<{ files: { name: string; path: string }[] }>(
      `/api/files/upload?path=${encodeURIComponent(dir)}`,
      { method: "POST", body: form }
    );
  },

  access: () => request<AccessInfo>("/api/admin/access"),

  getShare: () => request<{ path: string }>("/api/admin/share"),

  setShare: (path: string) =>
    request<{ path: string }>("/api/admin/share", {
      method: "PUT",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ path }),
    }),

  listDirs: (path: string) =>
    request<LocalDirList>(`/api/admin/dirs?path=${encodeURIComponent(path)}`),

  listDevices: () => request<{ devices: Device[] }>("/api/admin/devices"),

  ban: (id: string) =>
    request<Device>(`/api/admin/devices/${encodeURIComponent(id)}/ban`, { method: "POST" }),

  unban: (id: string) =>
    request<Device>(`/api/admin/devices/${encodeURIComponent(id)}/unban`, { method: "POST" }),

  listTransfers: () =>
    request<{ transfers: TransferRecord[] }>("/api/admin/transfers"),
};
