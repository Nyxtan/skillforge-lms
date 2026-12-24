import { BrowserRouter, Link, Route, Routes } from "react-router-dom";
import HomePage from "./pages/HomePage";
import LoginPage from "./pages/LoginPage";
import RegisterPage from "./pages/RegisterPage";
import AdminPage from "./pages/AdminPage";

export default function App() {
  return (
    <BrowserRouter>
      <header style={{ borderBottom: "1px solid #222", padding: "14px 24px", display: "flex", justifyContent: "space-between", alignItems: "center", background: "#0b0b0d", color: "#fff" }}>
        <Link to="/" style={{ fontWeight: 700, fontSize: 18, color: "#7c3aed", textDecoration: "none" }}>SkillForge LMS</Link>
        <nav style={{ display: "flex", gap: 16, fontSize: 14 }}>
          <Link to="/" style={{ color: "#ddd", textDecoration: "none" }}>Courses</Link>
          <Link to="/admin" style={{ color: "#ddd", textDecoration: "none" }}>Admin</Link>
          <Link to="/login" style={{ color: "#ddd", textDecoration: "none" }}>Login</Link>
          <Link to="/register" style={{ color: "#ddd", textDecoration: "none" }}>Register</Link>
        </nav>
      </header>
      <Routes>
        <Route path="/" element={<HomePage />} />
        <Route path="/login" element={<LoginPage />} />
        <Route path="/register" element={<RegisterPage />} />
        <Route path="/admin" element={<AdminPage />} />
      </Routes>
    </BrowserRouter>
  );
}
