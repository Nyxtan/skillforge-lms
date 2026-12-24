import { useState } from "react";
import { BrowserRouter, Link, Navigate, Route, Routes, useNavigate } from "react-router-dom";
import AdminLoginPage from "./pages/AdminLoginPage";
import CatalogPage from "./pages/CatalogPage";
import RecordsPage from "./pages/RecordsPage";
import UsersPage from "./pages/UsersPage";
import AuditLogsPage from "./pages/AuditLogsPage";

function AdminShell() {
  const [admin, setAdmin] = useState(() => {
    try { return JSON.parse(localStorage.getItem("adminUser") || "null"); } catch { return null; }
  });
  const navigate = useNavigate();

  const onLogin = (u, token) => {
    localStorage.setItem("adminToken", token);
    localStorage.setItem("adminUser", JSON.stringify(u));
    setAdmin(u);
  };

  const onLogout = () => {
    localStorage.removeItem("adminToken");
    localStorage.removeItem("adminUser");
    setAdmin(null);
    navigate("/login");
  };

  return (
    <div className="min-h-screen bg-zinc-950 text-zinc-100">
      <header className="border-b border-zinc-800 bg-zinc-950 px-4 py-3.5">
        <div className="mx-auto flex max-w-6xl flex-wrap items-center justify-between gap-3">
          <Link to="/" className="font-bold text-lg" style={{ color: "#7c3aed" }}>SkillForge Admin</Link>
          {admin && (
            <nav className="flex flex-wrap items-center gap-4 text-sm text-zinc-300">
              <Link to="/" className="hover:text-white">Courses</Link>
              <Link to="/records" className="hover:text-white">Enrollments</Link>
              <Link to="/users" className="hover:text-white">Students &amp; Admins</Link>
              <Link to="/audit" className="hover:text-white">Audit Logs</Link>
              <span className="text-xs text-zinc-500">[{admin.role}]</span>
              <button type="button" onClick={onLogout} className="rounded-sm border border-zinc-700 px-2.5 py-1 text-xs hover:bg-zinc-900">Logout</button>
            </nav>
          )}
        </div>
      </header>
      <Routes>
        <Route path="/login" element={<AdminLoginPage onLogin={onLogin} />} />
        <Route path="/" element={admin ? <CatalogPage /> : <Navigate to="/login" />} />
        <Route path="/records" element={admin ? <RecordsPage /> : <Navigate to="/login" />} />
        <Route path="/users" element={admin ? <UsersPage currentAdmin={admin} /> : <Navigate to="/login" />} />
        <Route path="/audit" element={admin ? <AuditLogsPage /> : <Navigate to="/login" />} />
      </Routes>
    </div>
  );
}

export default function App() {
  return <BrowserRouter><AdminShell /></BrowserRouter>;
}
