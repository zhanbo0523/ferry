import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { QRCodeSVG } from "qrcode.react";
import { api } from "../api";
import type { AccessInfo, Session } from "../types";
import DirPicker from "../components/DirPicker";

export default function HomePage({ session, onChanged }: { session: Session; onChanged: () => void }) {
  const [sharePath, setSharePath] = useState("");
  const [access, setAccess] = useState<AccessInfo | null>(null);
  const [url, setUrl] = useState("");
  const [picking, setPicking] = useState(false);
  const [error, setError] = useState("");

  const load = async () => {
    setError("");
    try {
      const [share, acc] = await Promise.all([api.getShare(), api.access()]);
      setSharePath(share.path);
      setAccess(acc);
      setUrl((current) => {
        if (current && acc.urls.includes(current)) return current;
        return acc.urls[0] || `http://127.0.0.1:${acc.port}`;
      });
    } catch (err) {
      setError(err instanceof Error ? err.message : "无法读取主机信息");
    }
  };

  useEffect(() => {
    void load();
  }, []);

  const pick = async (path: string) => {
    await api.setShare(path);
    setPicking(false);
    await load();
    onChanged();
  };

  return (
    <div className="stack">
      {error && <div className="banner error">{error}</div>}
      {!session.shareReady && !picking && (
        <div className="banner info">请先选择一个共享目录。在此之前，局域网里的访客不能浏览或传输文件。</div>
      )}

      {picking ? (
        <DirPicker onPick={pick} onCancel={() => setPicking(false)} />
      ) : (
        <div className="card">
          <h2>共享目录</h2>
          <p className="lead">这是唯一的共享根目录。之后可以更换，更换后访客看到的就是新目录。</p>
          <div className="path-box">{sharePath || "尚未选择"}</div>
          <div className="actions" style={{ marginTop: 18 }}>
            <button className="btn" type="button" onClick={() => setPicking(true)}>
              {sharePath ? "更换目录" : "选择目录"}
            </button>
            {sharePath && (
              <Link className="btn secondary" to="/files" style={{ display: "inline-flex", alignItems: "center" }}>
                浏览文件
              </Link>
            )}
          </div>
        </div>
      )}

      <div className="card">
        <h2>局域网访问地址</h2>
        <p className="lead">把下面的地址或二维码发给同一局域网里需要传文件的人。他们用浏览器打开即可。</p>
        <div className="grid-2">
          <div className="stack">
            {(access?.urls || []).length === 0 && (
              <div className="muted">没有检测到局域网地址。请确认这台电脑已连接网络，或先用 http://127.0.0.1:{access?.port || 8787} 在本机访问。</div>
            )}
            {(access?.urls || []).map((u) => (
              <button
                key={u}
                type="button"
                className="btn secondary"
                style={u === url ? { borderColor: "var(--teal)", color: "var(--teal-dark)" } : undefined}
                onClick={() => setUrl(u)}
              >
                {u}
              </button>
            ))}
            {url && <div className="url-box">{url}</div>}
            <div className="actions">
              <Link className="btn secondary" to="/devices">
                设备列表
              </Link>
              <Link className="btn secondary" to="/transfers">
                传输记录
              </Link>
            </div>
          </div>
          <div className="qr">{url ? <QRCodeSVG value={url} size={180} /> : <span className="muted">暂无地址</span>}</div>
        </div>
      </div>
    </div>
  );
}
