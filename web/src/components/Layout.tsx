import type { ReactNode } from "react";
import { NavLink } from "react-router-dom";
import type { Session } from "../types";

export default function Layout({ session, children }: { session: Session; children: ReactNode }) {
  return (
    <div className="app">
      <header className="topbar">
        <NavLink to={session.isLocal ? "/" : "/files"} className="brand">
          <div className="logo">渡</div>
          <div>
            <h1>Ferry</h1>
            <p>局域网文件共享</p>
          </div>
        </NavLink>
        {session.registered && session.device?.status !== "banned" && (
          <nav className="nav">
            {session.isLocal && (
              <NavLink to="/" end>
                主机首页
              </NavLink>
            )}
            <NavLink to="/files">文件</NavLink>
            {session.isLocal && (
              <>
                <NavLink to="/devices">设备</NavLink>
                <NavLink to="/transfers">传输记录</NavLink>
              </>
            )}
          </nav>
        )}
      </header>
      {children}
    </div>
  );
}
