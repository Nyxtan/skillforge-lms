import { useState, useEffect } from "react";
import { Link } from "react-router-dom";
import { CheckCircle, Loader2, XCircle } from "lucide-react";
import api from "../api";

const QUIZ_QUESTIONS = [
  { prompt: "1. Which HTTP status code should be returned for a malformed ObjectID?", options: ["200 OK", "400 Bad Request", "404 Not Found", "500 Internal Server Error"] },
  { prompt: "2. How should the backend behave when Redis is temporarily unavailable?", options: ["Panic immediately", "Degrade gracefully to MongoDB", "Return empty JSON forever", "Disable authentication"] },
  { prompt: "3. Where should authoritative price and ownership checks execute?", options: ["Browser localStorage", "CSS styles", "Backend API handlers", "Client query params"] },
];

export default function DashboardPage({ user }) {
  const [records, setRecords] = useState([]);
  const [loading, setLoading] = useState(true);
  const [msg, setMsg] = useState("");
  const [quizAnswers, setQuizAnswers] = useState({});

  const load = () => {
    if (!user) { setLoading(false); return; }
    setLoading(true);
    api.get("/enrollments/my").then((r) => setRecords(r.data?.data || [])).catch(() => setRecords([])).finally(() => setLoading(false));
  };
  useEffect(() => { load(); }, [user]);

  const handleCancel = async (id) => {
    await api.put(`/enrollments/${id}/cancel`);
    setMsg("Enrollment cancelled.");
    load();
  };

  const handleCompleteLesson = async (id, lessonId) => {
    await api.post(`/enrollments/${id}/complete-lesson`, { lessonId });
    setMsg("Lesson progress saved!");
    load();
  };

  const setAnswer = (recId, qIdx, optIdx) => {
    setQuizAnswers((prev) => {
      const cur = prev[recId] ? [...prev[recId]] : [1, 1, 2];
      cur[qIdx] = optIdx;
      return { ...prev, [recId]: cur };
    });
  };

  const handleQuizSubmit = async (id) => {
    const answers = quizAnswers[id] || [1, 1, 2];
    const res = await api.post(`/enrollments/${id}/quiz`, { answers });
    setMsg(`Quiz graded: ${res.data?.data?.quizScore ?? 0} / 3`);
    load();
  };

  if (!user) return (
    <div className="mx-auto max-w-3xl px-4 py-16 text-center space-y-4">
      <h1 className="text-2xl font-bold text-white">Sign in to open your Learning Studio</h1>
      <Link to="/login" className="inline-block rounded-sm px-5 py-2.5 text-sm font-semibold text-white" style={{ backgroundColor: "#7c3aed" }}>Go to Sign In</Link>
    </div>
  );

  return (
    <div className="mx-auto max-w-5xl px-4 py-8 space-y-8">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div><h1 className="text-2xl font-bold text-white">My Learning Studio</h1><p className="text-sm text-zinc-400">{user.name} · {user.userCode}</p></div>
        <Link to="/" className="text-sm underline text-zinc-300">Browse Courses</Link>
      </div>
      {msg && <div className="rounded-sm border border-emerald-500/30 bg-emerald-500/10 p-3 text-sm text-emerald-300">{msg}</div>}
      {loading ? <div className="py-12 text-center"><Loader2 className="mx-auto h-6 w-6 animate-spin" /></div> : records.length === 0 ? (
        <div className="rounded-md border border-zinc-800 bg-zinc-900/40 p-10 text-center text-zinc-400">No active enrollments yet.</div>
      ) : (
        <div className="space-y-6">
          {records.map((rec) => {
            const selected = quizAnswers[rec._id] || [1, 1, 2];
            return (
              <div key={rec._id} className="rounded-md border border-violet-950/80 bg-zinc-900/60 p-5 space-y-4">
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <div>
                    <span className="font-mono text-xs text-violet-300">{rec.referenceCode}</span>
                    <h3 className="text-base font-semibold text-white">{rec.targetTitle}</h3>
                  </div>
                  <div className="flex items-center gap-2">
                    <span className="rounded-sm bg-zinc-800 px-2.5 py-1 text-xs capitalize text-zinc-200">{rec.status}</span>
                    {rec.status !== "cancelled" && rec.status !== "completed" && (
                      <button type="button" onClick={() => handleCancel(rec._id)} className="inline-flex items-center gap-1 rounded-sm border border-red-500/40 px-2.5 py-1 text-xs text-red-300"><XCircle className="h-3.5 w-3.5" /> Drop</button>
                    )}
                  </div>
                </div>

                <div className="space-y-2 border-t border-zinc-800 pt-3">
                  <div className="flex justify-between text-xs text-zinc-400">
                    <span>Course Progress: <strong className="text-white">{rec.progress || 0}%</strong></span>
                    <span>{rec.quizSubmitted ? `Quiz Score: ${rec.quizScore} / 3` : "Quiz pending"}</span>
                  </div>
                  <div className="h-2 w-full rounded-full bg-zinc-800 overflow-hidden">
                    <div className="h-full transition-all" style={{ width: `${rec.progress || 0}%`, backgroundColor: "#7c3aed" }} />
                  </div>
                  <div className="flex flex-wrap gap-2 pt-1">
                    {["l1", "l2", "l3"].map((lid, idx) => {
                      const done = rec.completedLessons?.includes(lid);
                      return (
                        <button key={lid} type="button" onClick={() => handleCompleteLesson(rec._id, lid)} className={`inline-flex items-center gap-1 rounded-sm border px-3 py-1 text-xs ${done ? "border-emerald-500/40 bg-emerald-500/10 text-emerald-300" : "border-zinc-700 text-zinc-300 hover:bg-zinc-800"}`}>
                          <CheckCircle className="h-3.5 w-3.5" /> {done ? `Module ${idx + 1} Completed` : `Complete Module ${idx + 1}`}
                        </button>
                      );
                    })}
                  </div>
                </div>

                <div className="border-t border-zinc-800 pt-3 space-y-3">
                  <p className="text-xs font-semibold uppercase tracking-wider text-violet-300">Module Quiz</p>
                  <div className="grid grid-cols-1 gap-3 md:grid-cols-3">
                    {QUIZ_QUESTIONS.map((q, qIdx) => (
                      <div key={qIdx} className="rounded-sm border border-zinc-800 bg-zinc-950/70 p-3 space-y-1.5 text-xs">
                        <p className="font-medium text-white">{q.prompt}</p>
                        {q.options.map((opt, optIdx) => (
                          <label key={optIdx} className="flex items-center gap-2 text-zinc-300 cursor-pointer">
                            <input type="radio" name={`${rec._id}-q${qIdx}`} checked={selected[qIdx] === optIdx} onChange={() => setAnswer(rec._id, qIdx, optIdx)} />
                            <span>{opt}</span>
                          </label>
                        ))}
                      </div>
                    ))}
                  </div>
                  <button type="button" onClick={() => handleQuizSubmit(rec._id)} className="rounded-sm px-4 py-1.5 text-xs font-semibold text-white" style={{ backgroundColor: "#7c3aed" }}>Submit Quiz</button>
                </div>
              </div>
            );
          })}
        </div>
      )}
    </div>
  );
}