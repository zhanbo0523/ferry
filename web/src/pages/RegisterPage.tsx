import { FormEvent, useState } from "react";
import { api } from "../api";

export default function RegisterPage({ onRegistered }: { onRegistered: () => Promise<void> | void }) {
  const [name, setName] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  const submit = async (e: FormEvent) => {
    e.preventDefault();
    setError("");
    setBusy(true);
    try {
      await api.register(name);
      await onRegistered();
    } catch (err) {
      setError(err instanceof Error ? err.message : "登记失败");
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="center-page">
      <div className="card">
        <h2>给这台设备起个名字</h2>
        <p className="lead">第一次访问需要登记设备名称。名称会显示在主机的设备列表和传输记录里。</p>
        {error && <div className="banner error">{error}</div>}
        <form className="stack" onSubmit={submit}>
          <input
            type="text"
            autoFocus
            maxLength={64}
            placeholder="例如：小王的手机"
            value={name}
            onChange={(e) => setName(e.target.value)}
          />
          <button className="btn" type="submit" disabled={busy || !name.trim()}>
            {busy ? "正在登记…" : "进入"}
          </button>
        </form>
      </div>
    </div>
  );
}
