import { useState } from "react";
import { useNavigate } from "react-router-dom";
import api from "../api";

export default function LoginPage() {
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);
  const navigate = useNavigate();

  const handleSubmit = async (e) => {
    e.preventDefault();
    setError("");
    setLoading(true);
    try {
      const res = await api.post("/auth/login", { email, password });
      localStorage.setItem("token", res.data.token);
      localStorage.setItem("user", JSON.stringify(res.data.user));
      navigate("/");
    } catch (err) {
      // Bug: Treats 503 outage the same as 401 invalid credentials.
      setError("Incorrect email or password");
    } finally {
      setLoading(false);
    }
  };

  return (
    <main style={{ maxWidth: 420, margin: "48px auto", padding: 24, border: "1px solid #27272a", borderRadius: 6, background: "#111114", color: "#fff" }}>
      <h2>Sign In</h2>
      {error && <p style={{ color: "#f87171", fontSize: 13 }}>{error}</p>}
      <form onSubmit={handleSubmit} style={{ display: "flex", flexDirection: "column", gap: 12 }}>
        <input type="email" placeholder="Email" value={email} onChange={(e) => setEmail(e.target.value)} required style={{ padding: 10, background: "#18181b", color: "#fff", border: "1px solid #333" }} />
        {/* Bug: Missing password visibility toggle. */}
        <input type="password" placeholder="Password" value={password} onChange={(e) => setPassword(e.target.value)} required style={{ padding: 10, background: "#18181b", color: "#fff", border: "1px solid #333" }} />
        {/* Bug: Disabled when error is present so 401 blocks retry without refresh. */}
        <button type="submit" disabled={loading || Boolean(error)} style={{ padding: 10, background: "#7c3aed", color: "#fff", border: 0, cursor: "pointer" }}>
          {loading ? "Signing in..." : "Sign In"}
        </button>
      </form>
    </main>
  );
}
