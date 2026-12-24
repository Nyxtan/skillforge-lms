import { useEffect, useState } from "react";
import api from "../api";

const FILTERS = ["All", "Beginner", "Intermediate", "Advanced"];

export default function HomePage() {
  const [items, setItems] = useState([]);
  const [filter, setFilter] = useState("All");
  const [loading, setLoading] = useState(true);

  // Bug: No AbortController / request sequence guard (stale response overwrites latest filter).
  useEffect(() => {
    setLoading(true);
    api.get("/courses", { params: filter === "All" ? {} : { level: filter } })
      .then((res) => setItems(res.data?.data || []))
      .catch(() => setItems([]))
      .finally(() => setLoading(false));
  }, [filter]);

  return (
    <main style={{ maxWidth: 960, margin: "32px auto", padding: "0 16px", color: "#f4f4f5" }}>
      <h1 style={{ fontSize: 28, marginBottom: 8 }}>SkillForge LMS</h1>
      <p style={{ color: "#a1a1aa", marginBottom: 20 }}>Online course catalog, enrollments, lesson progress tracking, and instructor studio.</p>
      <div style={{ display: "flex", gap: 8, marginBottom: 24 }}>
        {FILTERS.map((f) => (
          <button
            key={f}
            onClick={() => setFilter(f)}
            style={{
              padding: "6px 14px",
              borderRadius: 4,
              border: "1px solid #333",
              background: filter === f ? "#7c3aed" : "#18181b",
              color: "#fff",
              cursor: "pointer"
            }}
          >
            {f}
          </button>
        ))}
      </div>
      {loading ? <p>Loading...</p> : (
        <div style={{ display: "grid", gridTemplateColumns: "repeat(auto-fill, minmax(260px, 1fr))", gap: 16 }}>
          {items.map((item) => (
            <div key={item._id} style={{ border: "1px solid #27272a", borderRadius: 6, padding: 16, background: "#111114" }}>
              {/* Bug: No fallback image when imageUrl is empty or broken. */}
              <img src={item.imageUrl} alt={item.title} style={{ width: "100%", height: 140, objectFit: "cover", borderRadius: 4, marginBottom: 10 }} />
              <h3 style={{ margin: "0 0 6px" }}>{item.title}</h3>
              <p style={{ fontSize: 13, color: "#a1a1aa" }}>{item.description}</p>
            </div>
          ))}
        </div>
      )}
    </main>
  );
}
