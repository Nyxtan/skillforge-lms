import { BrowserRouter, Link, Route, Routes } from "react-router-dom";
import AdminLoginPage from "./pages/AdminLoginPage";
import CatalogPage from "./pages/CatalogPage";
import RecordsPage from "./pages/RecordsPage";
import UsersPage from "./pages/UsersPage";
import AuditLogsPage from "./pages/AuditLogsPage";

export default function App() {
  return (
    <BrowserRouter>
      <header style={{ borderBottom: "1px solid #27272a", padding: "14px 24px", display: "flex", justifyContent: "space-between", alignItems: "center", background: "#09090b", color: "#fff" }}>
        <Link to="/" style={{ fontWeight: 700, fontSize: 18, color: "#7c3aed", textDecoration: "none" }}>SkillForge LMS Admin</Link>
        <nav style={{ display: "flex", gap: 16, fontSize: 14 }}>
          <Link to="/" style={{ color: "#ddd", textDecoration: "none" }}>Courses</Link>
          <Link to="/records" style={{ color: "#ddd", textDecoration: "none" }}>Enrollments</Link>
          <Link to="/users" style={{ color: "#ddd", textDecoration: "none" }}>Students &amp; Admins</Link>
          <Link to="/audit" style={{ color: "#ddd", textDecoration: "none" }}>Audit Logs</Link>
          <Link to="/login" style={{ color: "#ddd", textDecoration: "none" }}>Login</Link>
        </nav>
      </header>
      <Routes>
        <Route path="/" element={<CatalogPage />} />
        <Route path="/records" element={<RecordsPage />} />
        <Route path="/users" element={<UsersPage />} />
        <Route path="/audit" element={<AuditLogsPage />} />
        <Route path="/login" element={<AdminLoginPage />} />
      </Routes>
    </BrowserRouter>
  );
}
