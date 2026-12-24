import { useState } from "react";
import api, { uploadImage } from "../api";

export default function AdminPage() {
  const [title, setTitle] = useState("");
  const [category, setCategory] = useState("Beginner");
  const [price, setPrice] = useState("0");
  const [file, setFile] = useState(null);
  const [message, setMessage] = useState("");

  // Bug: Non-admin users see Admin controls and hit 403 on submit.
  const handleCreate = async (e) => {
    e.preventDefault();
    setMessage("");
    try {
      let imageUrl = "";
      if (file) imageUrl = await uploadImage(file);
      await api.post("/courses", {
        title,
        level: category,
        price: Number(price),
        imageUrl,
      });
      setMessage("Course created");
    } catch (err) {
      setMessage(err.response?.data?.error || "Action failed");
    }
  };

  return (
    <main style={{ maxWidth: 520, margin: "40px auto", padding: 24, border: "1px solid #27272a", borderRadius: 6, background: "#111114", color: "#fff" }}>
      <h2>Admin Panel — Create Course</h2>
      {message && <p style={{ fontSize: 13, color: "#fbbf24" }}>{message}</p>}
      <form onSubmit={handleCreate} style={{ display: "flex", flexDirection: "column", gap: 12 }}>
        <input placeholder="Title" value={title} onChange={(e) => setTitle(e.target.value)} required style={{ padding: 10, background: "#18181b", color: "#fff", border: "1px solid #333" }} />
        <input placeholder="level" value={category} onChange={(e) => setCategory(e.target.value)} style={{ padding: 10, background: "#18181b", color: "#fff", border: "1px solid #333" }} />
        <input type="number" placeholder="Price" value={price} onChange={(e) => setPrice(e.target.value)} style={{ padding: 10, background: "#18181b", color: "#fff", border: "1px solid #333" }} />
        <input type="file" accept="image/*" onChange={(e) => setFile(e.target.files?.[0] || null)} />
        <button type="submit" style={{ padding: 10, background: "#7c3aed", color: "#fff", border: 0, cursor: "pointer" }}>Create Course</button>
      </form>
    </main>
  );
}
