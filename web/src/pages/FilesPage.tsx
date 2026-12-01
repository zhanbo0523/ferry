import { DragEvent, useEffect, useMemo, useRef, useState } from "react";
import { Link } from "react-router-dom";
import { api } from "../api";
import { formatSize, formatTime } from "../format";
import type { FileEntry, Session } from "../types";

export default function FilesPage({ session }: { session: Session }) {
  const [path, setPath] = useState("");
  const [entries, setEntries] = useState<FileEntry[]>([]);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const [over, setOver] = useState(false);
  const inputRef = useRef<HTMLInputElement>(null);

  const load = async (next: string) => {
    setError("");
    try {
      const data = await api.listFiles(next);
      setPath(data.path);
      setEntries(data.entries || []);
    } catch (err) {
      const e = err as Error & { error?: string };
      if (e.error === "share_not_set") {
        setEntries([]);
        setError("");
        setPath(next);
        return;
      }
      if (e.error === "device_banned") {
        window.location.reload();
        return;
      }
      setError(e.message || "无法列出文件");
    }
  };

  useEffect(() => {
    void load("");
  }, []);

  const crumbs = useMemo(() => {
    const parts = path ? path.split("/").filter(Boolean) : [];
    const items = [{ name: "共享根目录", path: "" }];
    let acc = "";
    for (const part of parts) {
      acc = acc ? `${acc}/${part}` : part;
      items.push({ name: part, path: acc });
    }
    return items;
  }, [path]);

  const parent = path.includes("/") ? path.slice(0, path.lastIndexOf("/")) : "";

  const enter = (e: FileEntry) => {
    if (e.isDir) {
      void load(path ? `${path}/${e.name}` : e.name);
    }
  };

  const uploadFiles = async (files: File[]) => {
    if (!files.length) return;
    setBusy(true);
    setError("");
    try {
      await api.upload(path, files);
      await load(path);
    } catch (err) {
      setError(err instanceof Error ? err.message : "上传失败");
    } finally {
      setBusy(false);
    }
  };

  const onDrop = (e: DragEvent) => {
    e.preventDefault();
    setOver(false);
    const files = Array.from(e.dataTransfer.files);
    void uploadFiles(files);
  };

  if (!session.shareReady && !session.isLocal) {
    return (
      <div className="card">
        <h2>等待主机选择目录</h2>
        <p className="lead">主机尚未选择共享目录，暂时不能浏览、上传或下载。请稍后再试。</p>
      </div>
    );
  }

  if (!session.shareReady && session.isLocal) {
    return (
      <div className="card">
        <h2>尚未选择共享目录</h2>
        <p className="lead">请先到主机首页选择一个目录，然后再浏览和传输文件。</p>
        <Link className="btn" to="/">
          前往首页选择目录
        </Link>
      </div>
    );
  }

  return (
    <div className="stack">
      {error && <div className="banner error">{error}</div>}
      <div className="card">
        <div className="crumb">
          {crumbs.map((c, i) => (
            <span key={c.path || "root"}>
              {i > 0 && <span> / </span>}
              <button type="button" onClick={() => void load(c.path)}>
                {c.name}
              </button>
            </span>
          ))}
        </div>
        <div className="row" style={{ marginBottom: 18 }}>
          {path !== "" && (
            <button type="button" className="btn secondary" onClick={() => void load(parent)}>
              返回上级
            </button>
          )}
          <button type="button" className="btn" onClick={() => inputRef.current?.click()} disabled={busy}>
            {busy ? "正在上传…" : "上传文件"}
          </button>
          <input
            ref={inputRef}
            className="hidden-input"
            type="file"
            multiple
            onChange={(e) => {
              const files = Array.from(e.target.files || []);
              e.target.value = "";
              void uploadFiles(files);
            }}
          />
        </div>
        <div
          className={`drop${over ? " over" : ""}`}
          onDragOver={(e) => {
            e.preventDefault();
            setOver(true);
          }}
          onDragLeave={() => setOver(false)}
          onDrop={onDrop}
        >
          将文件拖到这里，上传到当前目录。也可以一次选择多个文件。
        </div>
        <table>
          <thead>
            <tr>
              <th>名称</th>
              <th>大小</th>
              <th>修改时间</th>
              <th></th>
            </tr>
          </thead>
          <tbody>
            {entries.length === 0 && (
              <tr>
                <td colSpan={4} className="muted">
                  这个目录是空的
                </td>
              </tr>
            )}
            {entries.map((e) => (
              <tr key={e.name} className={e.isDir ? "file-row" : undefined} onClick={() => enter(e)}>
                <td>
                  {e.isDir ? "📁" : "📄"} {e.name}
                </td>
                <td>{e.isDir ? "—" : formatSize(e.size)}</td>
                <td>{formatTime(e.modTime)}</td>
                <td>
                  {!e.isDir && (
                    <a
                      className="btn secondary"
                      href={api.downloadUrl(path ? `${path}/${e.name}` : e.name)}
                      onClick={(ev) => ev.stopPropagation()}
                    >
                      下载
                    </a>
                  )}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
