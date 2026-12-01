import { useEffect, useState } from "react";
import { api } from "../api";
import type { LocalDirList } from "../types";

export default function DirPicker({
  onPick,
  onCancel,
}: {
  onPick: (path: string) => Promise<void> | void;
  onCancel: () => void;
}) {
  const [data, setData] = useState<LocalDirList | null>(null);
  const [typed, setTyped] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  const load = async (path: string) => {
    setError("");
    try {
      const next = await api.listDirs(path);
      setData(next);
      setTyped(next.path);
    } catch (err) {
      setError(err instanceof Error ? err.message : "无法浏览目录");
    }
  };

  useEffect(() => {
    void load("");
  }, []);

  const confirm = async (path: string) => {
    setBusy(true);
    setError("");
    try {
      await onPick(path);
    } catch (err) {
      setError(err instanceof Error ? err.message : "无法设置共享目录");
      setBusy(false);
    }
  };

  return (
    <div className="card">
      <h2>选择共享目录</h2>
      <p className="lead">浏览这台电脑上的文件夹，确认后作为唯一共享根目录。局域网访客只能看到这个目录里的内容。</p>
      {error && <div className="banner error">{error}</div>}
      <div className="crumb">
        <strong>当前位置</strong>
        <span className="path-box" style={{ padding: "6px 10px" }}>{data?.path || "…"}</span>
      </div>
      <div className="row" style={{ marginBottom: 16 }}>
        {data?.parent ? (
          <button type="button" className="btn secondary" onClick={() => void load(data.parent)}>
            上一级
          </button>
        ) : null}
        <button type="button" className="btn secondary" onClick={() => void load("")}>
          回到用户目录
        </button>
      </div>
      <div className="dir-list">
        {data?.entries.length === 0 && <div className="muted" style={{ padding: 16 }}>这个目录下没有子文件夹</div>}
        {data?.entries.map((d) => (
          <button type="button" key={d.path} onClick={() => void load(d.path)}>
            📁 {d.name}
          </button>
        ))}
      </div>
      <div className="stack" style={{ marginTop: 18 }}>
        <label>
          或输入绝对路径
          <input type="text" value={typed} onChange={(e) => setTyped(e.target.value)} placeholder="/绝对路径" />
        </label>
        <div className="actions">
          <button type="button" className="btn secondary" onClick={() => typed && void load(typed)}>
            打开该路径
          </button>
          <button
            type="button"
            className="btn"
            disabled={busy || !(typed || data?.path)}
            onClick={() => void confirm(typed || data?.path || "")}
          >
            {busy ? "正在确认…" : "使用此目录"}
          </button>
          <button type="button" className="btn secondary" onClick={onCancel}>
            取消
          </button>
        </div>
      </div>
    </div>
  );
}
