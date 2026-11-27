import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import {
  ArrowLeft,
  Check,
  CheckCircle2,
  Circle,
  Clock3,
  LoaderCircle,
  Send,
  ShieldCheck,
  Wifi,
  WifiOff,
} from "lucide-react";
import { Link, useNavigate, useParams } from "react-router-dom";
import { apiRequest, socketUrl, type ExamAttempt, type ExamQuestion } from "../api";
import { useAuth } from "../auth";

type SaveState = "saved" | "saving" | "unsaved";

function parseSelected(value: string): string[] {
  try {
    const parsed: unknown = JSON.parse(value);
    return Array.isArray(parsed) ? parsed.filter((item): item is string => typeof item === "string") : [];
  } catch {
    return value ? value.split(",").filter(Boolean) : [];
  }
}

function formatTime(seconds: number) {
  const hours = Math.floor(seconds / 3600);
  const minutes = Math.floor((seconds % 3600) / 60);
  const remaining = seconds % 60;
  return [hours, minutes, remaining].map((part) => String(part).padStart(2, "0")).join(":");
}

export default function ExamPage() {
  const { eventID = "" } = useParams();
  const { token, user, signOut } = useAuth();
  const navigate = useNavigate();
  const [attempt, setAttempt] = useState<ExamAttempt | null>(null);
  const [answers, setAnswers] = useState<Record<string, string>>({});
  const [saveStates, setSaveStates] = useState<Record<string, SaveState>>({});
  const [remainingSeconds, setRemainingSeconds] = useState(0);
  const [loading, setLoading] = useState(true);
  const [submitting, setSubmitting] = useState(false);
  const [confirmSubmit, setConfirmSubmit] = useState(false);
  const [warning, setWarning] = useState("");
  const [error, setError] = useState("");
  const [socketStatus, setSocketStatus] = useState<"connecting" | "online" | "offline">("connecting");
  const [locked, setLocked] = useState(false);
  const timers = useRef(new Map<string, number>());
  const answerRef = useRef(answers);
  const submitRef = useRef<() => Promise<void>>(async () => undefined);
  const busyRef = useRef(false);
  const socketRef = useRef<WebSocket | null>(null);

  useEffect(() => { answerRef.current = answers; }, [answers]);

  useEffect(() => {
    if (!token || !eventID) return;
    let active = true;
    setLoading(true);
    apiRequest<ExamAttempt>(`/siswa/ujian/${eventID}/mulai`, token, { method: "POST" })
      .then((data) => {
        if (!active) return;
        const savedAnswers: Record<string, string> = {};
        for (const question of data.soal) savedAnswers[question.id] = question.jawaban ?? "";
        setAttempt(data);
        setAnswers(savedAnswers);
        setSaveStates(Object.fromEntries(data.soal.map((question) => [question.id, "saved"])));
        setRemainingSeconds(Math.max(0, Math.ceil((new Date(data.batas_waktu).getTime() - Date.now()) / 1000)));
      })
      .catch((reason: unknown) => setError(reason instanceof Error ? reason.message : "Ujian gagal dimuat."))
      .finally(() => { if (active) setLoading(false); });
    return () => { active = false; };
  }, [eventID, token]);

  const flushAnswer = useCallback(async (questionID: string, value?: string) => {
    if (!token || !eventID) return;
    const timer = timers.current.get(questionID);
    if (timer !== undefined) window.clearTimeout(timer);
    timers.current.delete(questionID);
    const answer = value ?? answerRef.current[questionID] ?? "";
    setSaveStates((current) => ({ ...current, [questionID]: "saving" }));
    try {
      await apiRequest(`/siswa/ujian/${eventID}/jawab`, token, {
        method: "POST",
        body: JSON.stringify({ soal_id: questionID, jawaban: answer }),
      });
      setSaveStates((current) => ({ ...current, [questionID]: "saved" }));
    } catch (reason) {
      setSaveStates((current) => ({ ...current, [questionID]: "unsaved" }));
      setError(reason instanceof Error ? reason.message : "Jawaban belum tersimpan. Periksa koneksi.");
    }
  }, [eventID, token]);

  const updateAnswer = useCallback((questionID: string, value: string) => {
    setAnswers((current) => {
      const next = { ...current, [questionID]: value };
      answerRef.current = next;
      return next;
    });
    setSaveStates((current) => ({ ...current, [questionID]: "saving" }));
    const existing = timers.current.get(questionID);
    if (existing !== undefined) window.clearTimeout(existing);
    timers.current.set(questionID, window.setTimeout(() => {
      void flushAnswer(questionID, value);
    }, 500));
  }, [flushAnswer]);

  const performSubmit = useCallback(async () => {
    if (!token || busyRef.current || locked) return;
    busyRef.current = true;
    setSubmitting(true);
    setError("");
    try {
      await Promise.all(Object.entries(answerRef.current).map(([id, answer]) => flushAnswer(id, answer)));
      await apiRequest(`/siswa/ujian/${eventID}/submit`, token, { method: "POST" });
      setLocked(true);
      setConfirmSubmit(false);
      setWarning("Ujian berhasil dikumpulkan. Jawaban Anda telah diterima.");
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Ujian belum berhasil dikumpulkan. Silakan coba kembali.");
    } finally {
      busyRef.current = false;
      setSubmitting(false);
    }
  }, [eventID, flushAnswer, locked, token]);

  useEffect(() => { submitRef.current = performSubmit; }, [performSubmit]);

  useEffect(() => {
    if (!attempt || locked) return;
    const interval = window.setInterval(() => {
      const remaining = Math.max(0, Math.ceil((new Date(attempt.batas_waktu).getTime() - Date.now()) / 1000));
      setRemainingSeconds(remaining);
      if (remaining === 0) void submitRef.current();
    }, 1000);
    return () => window.clearInterval(interval);
  }, [attempt, locked]);

  useEffect(() => {
    if (!token || !eventID || !attempt) return;
    let socket: WebSocket | null = null;
    let retryTimer = 0;
    let heartbeat = 0;
    let retries = 0;
    let disposed = false;
    const connect = () => {
      if (disposed) return;
      setSocketStatus("connecting");
      socket = new WebSocket(socketUrl(eventID, token));
      socketRef.current = socket;
      socket.onopen = () => {
        retries = 0;
        setSocketStatus("online");
        heartbeat = window.setInterval(() => socket?.readyState === WebSocket.OPEN && socket.send(JSON.stringify({ type: "HEARTBEAT" })), 20000);
      };
      socket.onmessage = (event) => {
        try {
          const message = JSON.parse(event.data) as { type: string; data?: { message?: string; count?: number; limit?: number } };
          if (message.type === "WARNING") setWarning(`Perhatian: perpindahan tab ${message.data?.count ?? ""} dari ${message.data?.limit ?? ""} batas yang diizinkan.`);
          if (message.type === "EXAM_BLOCKED" || message.type === "EXAM_SUBMITTED") {
            setLocked(true);
            setWarning(message.data?.message ?? "Sesi ujian dihentikan oleh pengawas.");
          }
          if (message.type === "EXAM_UNBLOCKED") {
            setLocked(false);
            setWarning(message.data?.message ?? "Akses ujian dibuka kembali.");
          }
        } catch {
          setError("Pesan realtime dari server tidak dapat dibaca.");
        }
      };
      socket.onclose = () => {
        if (socketRef.current === socket) socketRef.current = null;
        window.clearInterval(heartbeat);
        setSocketStatus("offline");
        if (!disposed && retries < 5) {
          retries += 1;
          retryTimer = window.setTimeout(connect, Math.min(1000 * 2 ** (retries - 1), 10000));
        }
      };
      socket.onerror = () => setSocketStatus("offline");
    };
    connect();
    return () => {
      disposed = true;
      window.clearTimeout(retryTimer);
      window.clearInterval(heartbeat);
      socket?.close();
      socketRef.current = null;
    };
  }, [attempt, eventID, token]);

  useEffect(() => {
    if (!attempt) return;
    let away = false;
    const transmit = (type: string) => {
      const sockets = socketRef.current;
      if (sockets?.readyState === WebSocket.OPEN) sockets.send(JSON.stringify({ type }));
    };
    const visibility = () => {
      if (document.visibilityState === "hidden" && !away) {
        away = true;
        transmit("TAB_LEAVE");
        for (const [id, answer] of Object.entries(answerRef.current)) void flushAnswer(id, answer);
      } else if (document.visibilityState === "visible" && away) {
        away = false;
        transmit("TAB_RETURN");
      }
    };
    const blur = () => {
      if (!away) {
        away = true;
        transmit("BLUR");
      }
    };
    const focus = () => {
      if (away && document.visibilityState === "visible") {
        away = false;
        transmit("FOCUS");
      }
    };
    document.addEventListener("visibilitychange", visibility);
    window.addEventListener("blur", blur);
    window.addEventListener("focus", focus);
    return () => {
      document.removeEventListener("visibilitychange", visibility);
      window.removeEventListener("blur", blur);
      window.removeEventListener("focus", focus);
    };
  }, [attempt, flushAnswer]);

  useEffect(() => () => {
    for (const timer of timers.current.values()) window.clearTimeout(timer);
    timers.current.clear();
  }, []);

  const questions = attempt?.soal ?? [];
  const [currentIndex, setCurrentIndex] = useState(0);
  const currentQuestion = questions[currentIndex];
  const answeredCount = useMemo(() => Object.values(answers).filter((answer) => answer.trim() !== "").length, [answers]);

  if (loading) return <div className="grid min-h-screen place-items-center bg-canvas text-sm font-semibold text-muted"><LoaderCircle size={20} className="mr-2 animate-spin" /> Menyiapkan ujian...</div>;
  if (error && !attempt) return (
    <main className="grid min-h-screen place-items-center bg-canvas px-4">
      <section className="max-w-md rounded-2xl border border-line bg-white p-7 text-center shadow-card">
        <p role="alert" className="font-semibold text-red-800">{error}</p>
        <button type="button" onClick={() => navigate("/")} className="primary-button mx-auto mt-5"><ArrowLeft size={16} /> Kembali ke daftar ujian</button>
      </section>
    </main>
  );
  if (!attempt) return null;

  const minutesLeft = remainingSeconds / 60;
  const clockColor = minutesLeft <= 5 ? "text-red-700 bg-red-50" : minutesLeft <= 15 ? "text-amber-800 bg-amber-50" : "text-teal-800 bg-teal-50";

  return (
    <div className="min-h-screen bg-canvas">
      <header className="sticky top-0 z-20 border-b border-line bg-white/95 backdrop-blur">
        <div className="mx-auto flex min-h-[68px] max-w-[1440px] items-center justify-between gap-3 px-4 sm:px-7">
          <div className="flex min-w-0 items-center gap-3">
            <div className="grid h-10 w-10 shrink-0 place-items-center rounded-xl bg-teal-500 text-white"><ShieldCheck size={20} /></div>
            <div className="min-w-0">
              <p className="truncate text-sm font-extrabold text-ink">Sesi ujian aktif</p>
              <p className="truncate text-xs text-muted">{user?.nama_lengkap}</p>
            </div>
          </div>
          <div className="flex items-center gap-2 sm:gap-4">
            <span className={`hidden items-center gap-1.5 rounded-full px-3 py-2 text-xs font-bold sm:inline-flex ${socketStatus === "online" ? "bg-emerald-50 text-emerald-800" : "bg-amber-50 text-amber-800"}`}>
              {socketStatus === "online" ? <Wifi size={14} /> : <WifiOff size={14} />}
              {socketStatus === "online" ? "Terhubung" : "Menghubungkan"}
            </span>
            <span className={`inline-flex min-w-[106px] items-center justify-center gap-2 rounded-xl px-3 py-2.5 font-mono text-sm font-extrabold tabular-nums ${clockColor}`} aria-live="polite">
              <Clock3 size={16} />{formatTime(remainingSeconds)}
            </span>
          </div>
        </div>
      </header>

      <main className="mx-auto grid max-w-[1440px] gap-5 px-4 py-5 sm:px-7 sm:py-7 lg:grid-cols-[minmax(0,1fr)_290px]">
        <section className="min-w-0">
          {warning && (
            <div role="status" className="mb-4 flex items-start justify-between gap-3 rounded-xl border border-amber-200 bg-amber-50 px-4 py-3 text-sm font-semibold text-amber-900">
              <span>{warning}</span>
              <button type="button" onClick={() => setWarning("")} className="cursor-pointer text-amber-900">Tutup</button>
            </div>
          )}
          {error && <div role="alert" className="mb-4 rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-800">{error}</div>}
          {locked ? (
            <div className="rounded-2xl border border-red-200 bg-white p-7 shadow-card sm:p-10">
              <div className="grid h-12 w-12 place-items-center rounded-2xl bg-red-50 text-red-700"><ShieldCheck size={23} /></div>
              <h1 className="mt-5 text-2xl font-extrabold text-ink">Sesi ujian dihentikan</h1>
              <p className="mt-2 text-sm leading-6 text-muted">{warning || "Hubungi pengawas jika Anda memerlukan bantuan."}</p>
              <button type="button" onClick={() => navigate("/")} className="primary-button mt-6"><ArrowLeft size={16} /> Kembali ke daftar ujian</button>
            </div>
          ) : (
            <>
              <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
                <div>
                  <p className="text-xs font-bold uppercase tracking-[0.12em] text-teal-700">Pertanyaan {currentIndex + 1} dari {questions.length}</p>
                  <p className="mt-1 text-xs text-muted">Nilai soal: {currentQuestion?.bobot_poin ?? 0} poin</p>
                </div>
                <span className="inline-flex items-center gap-1.5 rounded-full bg-white px-3 py-1.5 text-xs font-semibold text-muted">
                  {saveStates[currentQuestion?.id ?? ""] === "saving" ? <LoaderCircle size={13} className="animate-spin" /> : <CheckCircle2 size={13} className="text-teal-600" />}
                  {saveStates[currentQuestion?.id ?? ""] === "saving" ? "Menyimpan..." : saveStates[currentQuestion?.id ?? ""] === "unsaved" ? "Belum tersimpan" : "Tersimpan otomatis"}
                </span>
              </div>
              {currentQuestion && (
                <QuestionCard
                  question={currentQuestion}
                  value={answers[currentQuestion.id] ?? ""}
                  disabled={locked || submitting}
                  onChange={(value) => updateAnswer(currentQuestion.id, value)}
                />
              )}
              <div className="mt-5 flex items-center justify-between gap-3">
                <button type="button" disabled={currentIndex === 0} onClick={() => setCurrentIndex((index) => Math.max(0, index - 1))} className="secondary-button">
                  <ArrowLeft size={16} /> Sebelumnya
                </button>
                {currentIndex < questions.length - 1 ? (
                  <button type="button" onClick={() => setCurrentIndex((index) => Math.min(questions.length - 1, index + 1))} className="primary-button">
                    Selanjutnya <ArrowLeft size={16} className="rotate-180" />
                  </button>
                ) : (
                  <button type="button" onClick={() => setConfirmSubmit(true)} disabled={submitting || locked} className="primary-button bg-ink hover:bg-slate-800">
                    <Send size={16} /> Kumpulkan ujian
                  </button>
                )}
              </div>
            </>
          )}
          {locked && <div className="mt-6"><button type="button" onClick={() => signOut()} className="text-sm font-bold text-muted underline">Keluar dari akun</button></div>}
        </section>

        <aside className="h-fit rounded-2xl border border-line bg-white p-5 shadow-card lg:sticky lg:top-[88px]">
          <div className="flex items-center justify-between">
            <h2 className="text-sm font-extrabold text-ink">Navigasi soal</h2>
            <span className="text-xs font-semibold text-muted">{answeredCount}/{questions.length} terjawab</span>
          </div>
          <div className="mt-4 grid grid-cols-6 gap-2 sm:grid-cols-8 lg:grid-cols-5">
            {questions.map((question, index) => {
              const isAnswered = Boolean(answers[question.id]?.trim());
              return (
                <button
                  key={question.id}
                  type="button"
                  aria-label={`Soal ${index + 1}${isAnswered ? ", sudah dijawab" : ", belum dijawab"}`}
                  aria-current={currentIndex === index ? "step" : undefined}
                  onClick={() => setCurrentIndex(index)}
                  disabled={!attempt.navigasi_soal && index !== currentIndex}
                  className={`grid h-10 min-w-10 cursor-pointer place-items-center rounded-lg border text-sm font-bold transition-colors duration-200 disabled:cursor-not-allowed disabled:opacity-40 ${
                    currentIndex === index ? "border-teal-600 bg-teal-600 text-white" :
                      isAnswered ? "border-teal-200 bg-teal-50 text-teal-800 hover:bg-teal-100" :
                        "border-line bg-white text-slate-600 hover:bg-slate-50"
                  }`}
                >
                  {index + 1}
                </button>
              );
            })}
          </div>
          <div className="mt-5 space-y-2 border-t border-line pt-4 text-xs text-muted">
            <p className="flex items-center gap-2"><Check size={14} className="text-teal-700" /> Jawaban tersimpan</p>
            <p className="flex items-center gap-2"><Circle size={14} /> Belum dijawab</p>
          </div>
          <button type="button" onClick={() => setConfirmSubmit(true)} disabled={submitting || locked} className="mt-5 flex min-h-11 w-full cursor-pointer items-center justify-center gap-2 rounded-xl border border-teal-200 text-sm font-bold text-teal-800 transition-colors hover:bg-teal-50 disabled:opacity-60">
            <Send size={15} /> Kumpulkan
          </button>
          <div className="mt-4 flex items-center gap-2 rounded-xl bg-canvas px-3 py-2.5 text-xs font-medium text-muted">
            {socketStatus === "online" ? <Wifi size={14} className="text-teal-700" /> : <WifiOff size={14} className="text-amber-700" />}
            {socketStatus === "online" ? "Pengawas terhubung" : "Menyambung ke pengawas"}
          </div>
        </aside>
      </main>

      {confirmSubmit && (
        <div className="fixed inset-0 z-50 grid place-items-center bg-ink/50 p-4" role="presentation" onMouseDown={(event) => event.target === event.currentTarget && setConfirmSubmit(false)}>
          <section role="dialog" aria-modal="true" aria-labelledby="submit-title" className="w-full max-w-md rounded-2xl bg-white p-6 shadow-2xl">
            <h2 id="submit-title" className="text-lg font-extrabold text-ink">Kumpulkan jawaban?</h2>
            <p className="mt-2 text-sm leading-6 text-muted">
              {answeredCount} dari {questions.length} soal telah dijawab. Setelah dikumpulkan, Anda tidak dapat mengubah jawaban.
            </p>
            <div className="mt-6 flex flex-col-reverse gap-2 sm:flex-row sm:justify-end">
              <button type="button" onClick={() => setConfirmSubmit(false)} className="secondary-button justify-center">Periksa lagi</button>
              <button type="button" onClick={() => void performSubmit()} disabled={submitting} className="primary-button justify-center">
                {submitting ? <LoaderCircle size={16} className="animate-spin" /> : <Send size={15} />}
                {submitting ? "Mengumpulkan..." : "Ya, kumpulkan"}
              </button>
            </div>
          </section>
        </div>
      )}
      {locked && warning.includes("berhasil dikumpulkan") && (
        <div className="fixed inset-0 z-40 grid place-items-center bg-ink/50 p-4" role="presentation">
          <section role="dialog" aria-modal="true" aria-labelledby="submitted-title" className="w-full max-w-md rounded-2xl bg-white p-7 text-center shadow-2xl">
            <div className="mx-auto grid h-14 w-14 place-items-center rounded-full bg-emerald-50 text-emerald-700"><CheckCircle2 size={28} /></div>
            <h2 id="submitted-title" className="mt-4 text-xl font-extrabold text-ink">Jawaban terkumpul</h2>
            <p className="mt-2 text-sm leading-6 text-muted">Terima kasih. Jawaban Anda telah tersimpan dengan aman.</p>
            <Link to="/" className="primary-button mt-6 justify-center"><ArrowLeft size={16} /> Kembali ke daftar ujian</Link>
          </section>
        </div>
      )}
    </div>
  );
}

function QuestionCard({
  question,
  value,
  disabled,
  onChange,
}: {
  question: ExamQuestion;
  value: string;
  disabled: boolean;
  onChange: (value: string) => void;
}) {
  const multi = question.tipe === "pg_kompleks";
  const textAnswer = question.tipe === "isian" || question.tipe === "essay";
  const selected = multi ? parseSelected(value) : [];

  if (textAnswer) {
    return (
      <article className="rounded-2xl border border-line bg-white p-5 shadow-card sm:p-8">
        <div className="mb-5 inline-flex rounded-full bg-teal-50 px-3 py-1 text-xs font-bold capitalize text-teal-800">{question.tipe === "essay" ? "Uraian" : "Isian singkat"}</div>
        <div className="whitespace-pre-wrap text-base font-semibold leading-7 text-ink">{question.konten}</div>
        <label className="mt-7 block text-sm font-semibold text-ink">Jawaban Anda
          {question.tipe === "essay" ? (
            <textarea rows={7} value={value} onChange={(event) => onChange(event.target.value)} disabled={disabled} className="field-input mt-2 min-h-40 resize-y leading-6" placeholder="Tuliskan jawaban dengan jelas..." />
          ) : (
            <input value={value} onChange={(event) => onChange(event.target.value)} disabled={disabled} className="field-input mt-2" placeholder="Ketik jawaban singkat..." />
          )}
        </label>
      </article>
    );
  }

  return (
    <article className="rounded-2xl border border-line bg-white p-5 shadow-card sm:p-8">
      <div className="mb-5 inline-flex rounded-full bg-teal-50 px-3 py-1 text-xs font-bold text-teal-800">{multi ? "Pilih semua jawaban yang benar" : "Pilih satu jawaban"}</div>
      {question.media_url && <img src={question.media_url} alt="Ilustrasi soal" className="mb-5 max-h-80 rounded-xl object-contain" />}
      <div className="whitespace-pre-wrap text-base font-semibold leading-7 text-ink">{question.konten}</div>
      <fieldset className="mt-7 space-y-3">
        <legend className="sr-only">Pilihan jawaban</legend>
        {question.opsi?.map((option, index) => {
          const checked = multi ? selected.includes(option.id) : value === option.id;
          return (
            <label key={option.id} className={`flex min-h-[54px] cursor-pointer items-start gap-3 rounded-xl border px-4 py-3.5 text-sm leading-6 transition-colors duration-200 ${checked ? "border-teal-500 bg-teal-50 text-ink" : "border-line bg-white text-slate-700 hover:bg-slate-50"} ${disabled ? "cursor-not-allowed opacity-60" : ""}`}>
              <input
                type={multi ? "checkbox" : "radio"}
                name={multi ? `question-${question.id}-${option.id}` : `question-${question.id}`}
                checked={checked}
                disabled={disabled}
                onChange={() => {
                  if (multi) {
                    const next = checked ? selected.filter((item) => item !== option.id) : [...selected, option.id];
                    onChange(JSON.stringify(next));
                  } else {
                    onChange(option.id);
                  }
                }}
                className="mt-1 h-4 w-4 shrink-0 accent-teal-600"
              />
              <span className="grid h-6 w-6 shrink-0 place-items-center rounded-full bg-canvas text-xs font-bold text-slate-600">{String.fromCharCode(65 + index)}</span>
              <span>{option.konten}</span>
            </label>
          );
        })}
      </fieldset>
    </article>
  );
}
