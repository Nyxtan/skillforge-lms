import { useEffect, useState } from "react";
import api from "../api";

export default function CatalogPage() {
  const [items, setItems] = useState([]);
  const [endDate, setEndDate] = useState("2027-03-31");
  const [msg, setMsg] = useState("");

  const load = () => api.get("/courses").then((r) => setItems(r.data?.data || [])).catch(() => setItems([]));
  useEffect(() => { load(); }, []);

  // Bug #22: Sends raw date string; backend stores string instead of time.Time.
  const handleUpdateDate = async (id) => {
    try {
      await api.put(`/courses/${id}`, { endDate });
      setMsg("Updated date");
      load();
    } catch (err) {
      setMsg(err.response?.data?.error || "Update failed");
    }
  };

  return (
    <main style={{ maxWidth: 920, margin: "32px auto", padding: "0 16px", color: "#fff" }}>
      <h2>Manage Courses</h2>
      {msg && <p style={{ color: "#fbbf24" }}>{msg}</p>}
      <div style={{ marginBottom: 16 }}>
        <label style={{ fontSize: 13, marginRight: 8 }}>Schedule / Deadline:</label>
        <input type="date" value={endDate} onChange={(e) => setEndDate(e.target.value)} style={{ padding: 6, background: "#18181b", color: "#fff", border: "1px solid #333" }} />
      </div>
      {items.map((it) => (
        <div key={it._id} style={{ display: "flex", justifyContent: "space-between", padding: 12, border: "1px solid #27272a", marginBottom: 8, background: "#111114" }}>
          <span>{it.title} ({it.endDate || "no date"})</span>
          <button onClick={() => handleUpdateDate(it._id)} style={{ padding: "6px 12px", background: "#7c3aed", color: "#fff", border: 0, cursor: "pointer" }}>Save Date</button>
        </div>
      ))}
    </main>
  );
}
