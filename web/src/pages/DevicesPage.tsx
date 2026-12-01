import { useEffect, useState } from "react";
import { api } from "../api";
import { formatTime } from "../format";
import type { Device } from "../types";

export default function DevicesPage() {
  const [devices, setDevices] = useState<Device[]>([]);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState<string>("");

  const load = async () => {
    try {
      const data = await api.listDevices();
      setDevices(data.devices || []);
    } catch (err) {
      setError(err instanceof Error ? err.message : "无法读取设备列表");
    }
  };

  useEffect(() => {
    void load();
  }, []);

  const act = async (d: Device) => {
    setBusy(d.id);
    setError("");
    try {
      if (d.status === "banned") {
        await api.unban(d.id);
      } else {
        await api.ban(d.id);
      }
      await load();
    } catch (err) {
      setError(err instanceof Error ? err.message : "操作失败");
    } finally {
      setBusy("");
    }
  };

  return (
    <div className="card">
      <h2>设备列表</h2>
      <p className="lead">禁止按设备身份生效，不按 IP。恢复后对方无需重新登记。被禁止的设备仍保留在列表中。</p>
      {error && <div className="banner error">{error}</div>}
      <table className="devices">
        <thead>
          <tr>
            <th>名称</th>
            <th>IP</th>
            <th>浏览器</th>
            <th>首次访问</th>
            <th>最近访问</th>
            <th>状态</th>
            <th></th>
          </tr>
        </thead>
        <tbody>
          {devices.length === 0 && (
            <tr>
              <td colSpan={7} className="muted">
                还没有设备访问过
              </td>
            </tr>
          )}
          {devices.map((d) => (
            <tr key={d.id}>
              <td>{d.name}</td>
              <td>{d.ip}</td>
              <td title={d.userAgent}>{shortUA(d.userAgent)}</td>
              <td>{formatTime(d.createdAt)}</td>
              <td>{formatTime(d.lastSeenAt)}</td>
              <td>
                <span className={`badge ${d.status === "banned" ? "ban" : "ok"}`}>
                  {d.status === "banned" ? "已禁止" : "正常"}
                </span>
              </td>
              <td>
                <button
                  type="button"
                  className={d.status === "banned" ? "btn" : "btn danger"}
                  disabled={busy === d.id}
                  onClick={() => void act(d)}
                >
                  {d.status === "banned" ? "恢复" : "禁止"}
                </button>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

function shortUA(ua: string): string {
  if (!ua) return "—";
  if (ua.length <= 36) return ua;
  return ua.slice(0, 36) + "…";
}
