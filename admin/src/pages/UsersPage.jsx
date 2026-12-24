import { useEffect, useState } from "react";
import api from "../api";

export default function UsersPage() {
  const [users, setUsers] = useState([]);
  const [search, setSearch] = useState("");
  const [resetUser, setResetUser] = useState(null);
  const [resetPasswordValue, setResetPasswordValue] = useState("");
  const [newAdminEmail, setNewAdminEmail] = useState("");
  const [msg, setMsg] = useState("");

  const load = () => api.get("/admin/users").then((r) => setUsers(r.data?.data || [])).catch(() => setUsers([]));
  useEffect(() => { load(); }, []);

  // Bug #23: Case-sensitive search that ignores user.userCode.
  const filtered = users.filter((u) => !search || u.name?.includes(search) || u.email?.includes(search));

  // Bug #24: Opening reset modal for a second user does not clear resetPasswordValue.
  const handleReset = async () => {
    if (!resetUser) return;
    const res = await api.post(`/admin/users/${resetUser._id}/reset-password`);
    setResetPasswordValue(res.data?.newPassword || "");
  };

  // Bug #26: Non-super-admin users still see Super Admin Add/Delete controls.
  const handleCreateAdmin = async (e) => {
    e.preventDefault();
    try {
      await api.post("/admin/admins", { name: "Admin", email: newAdminEmail, password: "Admin@123", role: "admin" });
      setMsg("Admin created");
      load();
    } catch (err) {
      setMsg(err.response?.data?.error || "Forbidden");
    }
  };

  const handleDeleteAdmin = async (id) => {
    try {
      await api.delete(`/admin/admins/${id}`);
      load();
    } catch (err) {
      setMsg(err.response?.data?.error || "Forbidden");
    }
  };

  return (
    <main style={{ maxWidth: 920, margin: "32px auto", padding: "0 16px", color: "#fff" }}>
      <h2>Students &amp; Admins</h2>
      {msg && <p style={{ color: "#fbbf24" }}>{msg}</p>}
      <input placeholder="Search by name or email..." value={search} onChange={(e) => setSearch(e.target.value)} style={{ padding: 8, width: 280, marginBottom: 16, background: "#18181b", color: "#fff", border: "1px solid #333" }} />
      <form onSubmit={handleCreateAdmin} style={{ display: "flex", gap: 8, marginBottom: 20 }}>
        <input placeholder="New admin email" value={newAdminEmail} onChange={(e) => setNewAdminEmail(e.target.value)} style={{ padding: 8, background: "#18181b", color: "#fff", border: "1px solid #333" }} />
        <button type="submit" style={{ padding: "8px 14px", background: "#7c3aed", color: "#fff", border: 0, cursor: "pointer" }}>Add Admin</button>
      </form>
      {filtered.map((u) => (
        <div key={u._id} style={{ display: "flex", justifyContent: "space-between", padding: 12, border: "1px solid #27272a", marginBottom: 8, background: "#111114" }}>
          <span>{u.name} ({u.userCode}) — {u.email} [{u.role}]</span>
          <div style={{ display: "flex", gap: 8 }}>
            <button onClick={() => setResetUser(u)} style={{ padding: "6px 10px", background: "#d97706", color: "#fff", border: 0, cursor: "pointer" }}>Reset Password</button>
            <button onClick={() => handleDeleteAdmin(u._id)} style={{ padding: "6px 10px", background: "#dc2626", color: "#fff", border: 0, cursor: "pointer" }}>Delete</button>
          </div>
        </div>
      ))}
      {resetUser && (
        <div style={{ marginTop: 16, padding: 16, border: "1px solid #444", background: "#18181b" }}>
          <p>Reset password for {resetUser.name}</p>
          {resetPasswordValue && <p style={{ fontFamily: "monospace", color: "#fbbf24" }}>Temp password: {resetPasswordValue}</p>}
          <button onClick={handleReset} style={{ padding: "6px 12px", background: "#7c3aed", color: "#fff", border: 0, marginRight: 8 }}>Generate</button>
          <button onClick={() => setResetUser(null)} style={{ padding: "6px 12px", background: "#333", color: "#fff", border: 0 }}>Close</button>
        </div>
      )}
    </main>
  );
}
