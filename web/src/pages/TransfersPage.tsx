import { useEffect, useState } from "react";
import { api } from "../api";
import { formatRecordSize, formatTime } from "../format";
import type { TransferRecord } from "../types";

export default function TransfersPage() {
  const [rows, setRows] = useState<TransferRecord[]>([]);
  const [error, setError] = useState("");

  useEffect(() => {
    api
      .listTransfers()
      .then((d) => setRows(d.transfers || []))
      .catch((err: Error) => setError(err.message));
  }, []);

  return (
    <div className="card">
      <h2>传输记录</h2>
      <p className="lead">按时间倒序显示每一次上传或下载：设备、动作、路径、大小、结果和时间。</p>
      {error && <div className="banner error">{error}</div>}
      <table className="transfers">
        <thead>
          <tr>
            <th>时间</th>
            <th>设备</th>
            <th>动作</th>
            <th>路径</th>
            <th>大小</th>
            <th>结果</th>
          </tr>
        </thead>
        <tbody>
          {rows.length === 0 && (
            <tr>
              <td colSpan={6} className="muted">
                还没有传输记录
              </td>
            </tr>
          )}
          {rows.map((r) => (
            <tr key={r.id}>
              <td>{formatTime(r.createdAt)}</td>
              <td>{r.deviceName || r.deviceId}</td>
              <td>{r.action === "upload" ? "上传" : "下载"}</td>
              <td>{r.path || "/"}</td>
              <td>{formatRecordSize(r.size)}</td>
              <td>
                <span className={`badge ${r.status === "success" ? "ok" : "fail"}`}>
                  {r.status === "success" ? "成功" : "失败"}
                </span>
                {r.error && <div className="muted">{r.error}</div>}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
