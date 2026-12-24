import { useState } from "react";
import { useNavigate } from "react-router-dom";
import api, { uploadImage } from "../api";

export default function RegisterPage() {
  const [name, setName] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [avatarFile, setAvatarFile] = useState(null);
  const [error, setError] = useState("");
  const navigate = useNavigate();

  const handleSubmit = async (e) => {
    e.preventDefault();
    setError("");
    try {
      // Bug: Optional photo upload blocks registration and wipes form state on failure.
      if (avatarFile) await uploadImage(avatarFile);
      await api.post("/auth/register", { name, email, password });
      navigate("/login");
    } catch (err) {
      setName("");
      setEmail("");
      setAvatarFile(null);
      setError(err.response?.data?.error || "Registration failed");
    }
  };

  return (
    <main style={{ maxWidth: 420, margin: "48px auto", padding: 24, border: "1px solid #27272a", borderRadius: 6, background: "#111114", color: "#fff" }}>
      <h2>Create Account</h2>
      {error && <p style={{ color: "#f87171", fontSize: 13 }}>{error}</p>}
      <form onSubmit={handleSubmit} style={{ display: "flex", flexDirection: "column", gap: 12 }}>
        <input placeholder="Full Name" value={name} onChange={(e) => setName(e.target.value)} required style={{ padding: 10, background: "#18181b", color: "#fff", border: "1px solid #333" }} />
        <input type="email" placeholder="Email" value={email} onChange={(e) => setEmail(e.target.value)} required style={{ padding: 10, background: "#18181b", color: "#fff", border: "1px solid #333" }} />
        <input type="password" placeholder="Password" value={password} onChange={(e) => setPassword(e.target.value)} required style={{ padding: 10, background: "#18181b", color: "#fff", border: "1px solid #333" }} />
        <input type="file" accept="image/*" onChange={(e) => setAvatarFile(e.target.files?.[0] || null)} />
        {/* Bug: Submit button is not disabled while in-flight. */}
        <button type="submit" style={{ padding: 10, background: "#7c3aed", color: "#fff", border: 0, cursor: "pointer" }}>
          Register
        </button>
      </form>
    </main>
  );
}
