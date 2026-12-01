export type DeviceStatus = "active" | "banned";

export type Device = {
  id: string;
  name: string;
  ip: string;
  userAgent: string;
  status: DeviceStatus;
  createdAt: string;
  lastSeenAt: string;
};

export type Session = {
  registered: boolean;
  isLocal: boolean;
  shareReady: boolean;
  device: Device | null;
};

export type FileEntry = {
  name: string;
  isDir: boolean;
  size: number;
  modTime: string;
};

export type FileList = {
  path: string;
  entries: FileEntry[];
};

export type TransferRecord = {
  id: string;
  deviceId: string;
  deviceName: string;
  action: "upload" | "download";
  path: string;
  status: "success" | "failed";
  error: string;
  size: number | null;
  createdAt: string;
};

export type AccessInfo = {
  port: number;
  urls: string[];
};

export type LocalDirList = {
  path: string;
  parent: string;
  entries: { name: string; path: string }[];
};

export type ApiError = {
  error: string;
  message?: string;
};
