import { useEffect, useState } from "react";
import { ArrowLeft, CheckCircle2, LoaderCircle } from "lucide-react";
import { Link, useParams } from "react-router-dom";
import { apiRequest } from "../api";
import { useAuth } from "../auth";

interface StudentResult {
  event_id: string;
  event_nama: string;
  status: string;
  skor: number;
  waktu_mulai?: string;
  waktu_selesai?: string;
  soal: { id: string; tipe: string; konten: string; jawaban: string; is_correct?: boolean; poin: number; bobot_poin: number }[];
}

export default function ResultPage() {
  const { eventID = "" } = useParams();
  const { token } = useAuth();
  const [result, setResult] = useState<StudentResult | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  useEffect(() => {
    if (!token || !eventID) return;
    let active = true;
    apiRequest<StudentResult>(`/siswa/ujian/${eventID}/hasil`, token)
      .then((data) => { if (active) setResult(data); })
      .catch((issue: unknown) => { if (active) setError(issue instanceof Error ? issue.message : "Hasil belum dapat dimuat."); })
      .finally(() => { if (active) setLoading(false); });
    return () => { active = false; };
  }, [eventID, token]);

  if (loading) return <div className="grid min-h-64 place-items-center text-muted"><LoaderCircle size={20} className="animate-spin" /></div>;
  if (error || !result) return <div role="alert" className="rounded-xl border border-red-200 bg-red-50 p-4 text-sm text-red-800">{error || "Hasil tidak tersedia."}</div>;

  return (
    <div className="mx-auto max-w-4xl space-y-6">
      <Link to="/" className="inline-flex min-h-10 items-center gap-2 text-sm font-bold text-muted hover:text-teal-700"><ArrowLeft size={16} /> Kembali ke daftar ujian</Link>
      <section className="rounded-2xl bg-teal-900 p-6 text-white sm:p-8">
        <p className="text-sm font-bold text-teal-100">Hasil ujian</p>
        <h1 className="mt-1 text-2xl font-extrabold sm:text-3xl">{result.event_nama}</h1>
        <div className="mt-6 grid gap-4 sm:grid-cols-3">
          <div className="rounded-xl bg-white/10 p-4"><p className="text-xs font-semibold text-teal-100">Skor akhir</p><p className="mt-1 text-3xl font-extrabold">{result.skor.toFixed(2)}</p></div>
          <div className="rounded-xl bg-white/10 p-4"><p className="text-xs font-semibold text-teal-100">Status</p><p className="mt-2 text-lg font-bold capitalize">{result.status.replace("_", " ")}</p></div>
          <div className="rounded-xl bg-white/10 p-4"><p className="text-xs font-semibold text-teal-100">Waktu selesai</p><p className="mt-2 text-sm font-bold">{result.waktu_selesai ? new Date(result.waktu_selesai).toLocaleString("id-ID", { dateStyle: "medium", timeStyle: "short" }) : "—"}</p></div>
        </div>
      </section>
      <section className="overflow-hidden rounded-2xl border border-line bg-white shadow-card">
        <div className="border-b border-line p-5"><h2 className="font-extrabold text-ink">Rincian jawaban</h2><p className="mt-1 text-sm text-muted">{result.soal.length} soal pada sesi ini.</p></div>
        <div className="divide-y divide-line">
          {result.soal.map((question, index) => (
            <article key={question.id} className="p-5">
              <div className="flex items-start justify-between gap-4">
                <div>
                  <p className="text-xs font-bold uppercase tracking-wide text-teal-700">Soal {index + 1} · {question.tipe.replace("_", " ")}</p>
                  <p className="mt-2 whitespace-pre-wrap text-sm font-semibold leading-6 text-ink">{question.konten}</p>
                </div>
                {question.is_correct !== undefined && (
                  <span className={`inline-flex shrink-0 items-center gap-1.5 rounded-full px-3 py-1.5 text-xs font-bold ${question.is_correct ? "bg-emerald-50 text-emerald-800" : "bg-red-50 text-red-700"}`}>
                    <CheckCircle2 size={14} /> {question.is_correct ? "Benar" : "Perlu ditinjau"}
                  </span>
                )}
              </div>
              <p className="mt-3 rounded-xl bg-canvas px-3 py-2.5 text-sm text-slate-700">Jawaban: {question.jawaban || "Tidak dijawab"}</p>
              <p className="mt-2 text-xs text-muted">Poin: {question.poin} dari {question.bobot_poin}</p>
            </article>
          ))}
        </div>
      </section>
    </div>
  );
}
