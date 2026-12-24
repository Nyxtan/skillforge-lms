import { useEffect, useState } from "react";
import api from "../api";

export default function AuditLogsPage() {
  const [logs, setLogs] = useState([]);
  const [page, setPage] = useState(1);
  const [totalPages, setTotalPages] = useState(1);

  useEffect(() => {
    api.get(`/admin/audit?page=${page}&limit=10`).then((r) => {
      setLogs(r.data?.data || []);
      setTotalPages(Math.max(1, Math.ceil((r.data?.total || 0) / 10)));
    }).catch(() => setLogs([]));
  }, [page]);

  // Bug #27: Next button is not disabled at totalPages and page upper-bound is unchecked.
  return (
    <main style={{ maxWidth: 920, margin: "32px auto", padding: "0 16px", color: "#fff" }}>
      <h2>Audit Logs</h2>
      {logs.map((l) => (
        <div key={l._id} style={{ padding: 10, borderBottom: "1px solid #27272a", fontSize: 13 }}>
          {l.actor} · {l.action} · {l.resource}
        </div>
      ))}
      <div style={{ display: "flex", gap: 12, marginTop: 16, alignItems: "center" }}>
        <button disabled={page === 1} onClick={() => setPage((p) => Math.max(1, p - 1))}>Previous</button>
        <span>Page {page} of {totalPages}</span>
        <button onClick={() => setPage((p) => p + 1)}>Next</button>
      </div>
    </main>
  );
}
