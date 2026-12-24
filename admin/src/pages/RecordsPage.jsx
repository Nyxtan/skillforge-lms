import { useEffect, useState } from "react";
import api from "../api";

export default function RecordsPage() {
  const [rows, setRows] = useState([]);
  const [msg, setMsg] = useState("");

  const load = () => api.get("/admin/records").then((r) => setRows(r.data?.data || [])).catch(() => setRows([]));
  useEffect(() => { load(); }, []);

  // Bug #25: Allows promoting/approving even cancelled/rejected records.
  const updateStatus = async (id, status) => {
    try {
      await api.put(`/enrollments/${id}/status`, { status });
      setMsg(`Updated status to ${status}`);
      load();
    } catch (err) {
      setMsg(err.response?.data?.error || "Failed");
    }
  };

  return (
    <main style={{ maxWidth: 920, margin: "32px auto", padding: "0 16px", color: "#fff" }}>
      <h2>Enrollments Management</h2>
      {msg && <p style={{ color: "#fbbf24" }}>{msg}</p>}
      {rows.map((row) => (
        <div key={row._id} style={{ display: "flex", justifyContent: "space-between", padding: 12, border: "1px solid #27272a", marginBottom: 8, background: "#111114" }}>
          <span>{row.userEmail || row._id} — <strong>{row.status}</strong></span>
          <div style={{ display: "flex", gap: 8 }}>
            <button onClick={() => updateStatus(row._id, "approved")} style={{ padding: "6px 10px", background: "#16a34a", color: "#fff", border: 0, cursor: "pointer" }}>Approve</button>
            <button onClick={() => updateStatus(row._id, "cancelled")} style={{ padding: "6px 10px", background: "#dc2626", color: "#fff", border: 0, cursor: "pointer" }}>Cancel</button>
          </div>
        </div>
      ))}
    </main>
  );
}
