import { useEffect, useState } from "react";
import { Navigate, Route, Routes, useLocation } from "react-router-dom";
import { api } from "./api";
import type { Session } from "./types";
import Layout from "./components/Layout";
import RegisterPage from "./pages/RegisterPage";
import DeniedPage from "./pages/DeniedPage";
import HomePage from "./pages/HomePage";
import FilesPage from "./pages/FilesPage";
import DevicesPage from "./pages/DevicesPage";
import TransfersPage from "./pages/TransfersPage";

export default function App() {
  const [session, setSession] = useState<Session | null>(null);
  const [error, setError] = useState("");
  const loc = useLocation();

  const reload = () => {
    return api
      .session()
      .then(setSession)
      .catch((e: Error) => setError(e.message));
  };

  useEffect(() => {
    void reload();
  }, [loc.pathname]);

  if (error && !session) {
    return (
      <div className="app">
        <div className="banner error">无法连接 Ferry 服务：{error}。请确认后端已启动。</div>
      </div>
    );
  }

  if (!session) {
    return (
      <div className="app">
        <p className="muted">正在加载…</p>
      </div>
    );
  }

  if (!session.registered) {
    return (
      <Layout session={session}>
        <RegisterPage onRegistered={reload} />
      </Layout>
    );
  }

  if (session.device?.status === "banned") {
    return (
      <Layout session={session}>
        <DeniedPage />
      </Layout>
    );
  }

  return (
    <Layout session={session}>
      <Routes>
        <Route
          path="/"
          element={session.isLocal ? <HomePage session={session} onChanged={reload} /> : <Navigate to="/files" replace />}
        />
        <Route path="/files" element={<FilesPage session={session} />} />
        <Route
          path="/devices"
          element={session.isLocal ? <DevicesPage /> : <Navigate to="/files" replace />}
        />
        <Route
          path="/transfers"
          element={session.isLocal ? <TransfersPage /> : <Navigate to="/files" replace />}
        />
        <Route path="*" element={<Navigate to={session.isLocal ? "/" : "/files"} replace />} />
      </Routes>
    </Layout>
  );
}
