import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import {
  ArrowLeft,
  Ban,
  CheckCircle2,
  Clock3,
  LoaderCircle,
  RefreshCw,
  ShieldAlert,
  ShieldCheck,
  UserRound,
  Wifi,
  WifiOff,
} from "lucide-react";
import { Link, useParams } from "react-router-dom";
import { apiRequest, socketUrl, type ProctorDashboard, type ProctorParticipant } from "../api";
import { useAuth } from "../auth";

function participantStatus(status: string) {
  const styles: Record<string, string> = {
    mengerjakan: "bg-teal-50 text-teal-800",
    selesai: "bg-slate-100 text-slate-700",
    diblokir: "bg-red-50 text-red-700",
    belum_mulai: "bg-amber-50 text-amber-800",
  };
  const labels: Record<string, string> = {
    mengerjakan: "Mengerjakan",
    selesai: "Selesai",
    diblokir: "Diblokir",
    belum_mulai: "Belum mulai",
  };
  return { className: styles[status] ?? "bg-slate-100 text-slate-700", label: labels[status] ?? status };
}

export default function ProctorPage() {
  const { eventID = "" } = useParams();
  const { token } = useAuth();
  const [dashboard, setDashboard] = useState<ProctorDashboard | null>(null);
  const [roomID, setRoomID] = useState("");
  const [loading, setLoading] = useState(true);
  const [refreshing, setRefreshing] = useState(false);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  const [working, setWorking] = useState("");
  const [connected, setConnected] = useState(false);
  const [minutes, setMinutes] = useState(10);
  const socketRef = useRef<WebSocket | null>(null);

  const loadDashboard = useCallback(async (background = false) => {
    if (!token || !eventID) return;
    if (background) setRefreshing(true);
    else setLoading(true);
    setError("");
    try {
      const query = roomID ? `?room_id=${encodeURIComponent(roomID)}` : "";
      const result = await apiRequest<ProctorDashboard>(`/ujian/${eventID}/pengawas/${query}`, token);
      setDashboard(result);
    } catch (issue) {
      setError(issue instanceof Error ? issue.message : "Dashboard pengawas gagal dimuat.");
    } finally {
      setLoading(false);
      setRefreshing(false);
    }
  }, [eventID, roomID, token]);

  useEffect(() => { void loadDashboard(); }, [loadDashboard]);

  useEffect(() => {
    if (!token || !eventID) return;
    let disposed = false;
    let retryTimer = 0;
    let retries = 0;
    const connect = () => {
      if (disposed) return;
      const socket = new WebSocket(socketUrl(eventID, token));
      socketRef.current = socket;
      socket.onopen = () => {
        retries = 0;
        setConnected(true);
        socket.send(JSON.stringify({ type: "HEARTBEAT" }));
      };
      socket.onmessage = () => { void loadDashboard(true); };
      socket.onclose = () => {
        setConnected(false);
        if (!disposed && retries < 5) {
          retries += 1;
          retryTimer = window.setTimeout(connect, Math.min(1000 * 2 ** (retries - 1), 10000));
        }
      };
      socket.onerror = () => setConnected(false);
    };
    connect();
    return () => {
      disposed = true;
      window.clearTimeout(retryTimer);
      socketRef.current?.close();
      socketRef.current = null;
    };
  }, [eventID, loadDashboard, token]);

  useEffect(() => {
    if (!eventID) return;
    const interval = window.setInterval(() => { void loadDashboard(true); }, 10000);
    return () => window.clearInterval(interval);
  }, [eventID, loadDashboard]);

  const reload = async () => {
    await loadDashboard(true);
    if (socketRef.current?.readyState === WebSocket.OPEN) {
      socketRef.current.send(JSON.stringify({ type: "HEARTBEAT" }));
    }
  };

  async function runControl(key: string, path: string, body?: unknown, confirmation?: string) {
    if (!token) return;
    if (confirmation && !window.confirm(confirmation)) return;
    setWorking(key);
    setError("");
    setNotice("");
    try {
      await apiRequest(path, token, {
        method: "POST",
        ...(body === undefined ? {} : { body: JSON.stringify(body) }),
      });
      setNotice("Perintah berhasil dikirim.");
      await loadDashboard(true);
    } catch (issue) {
      setError(issue instanceof Error ? issue.message : "Perintah gagal diproses.");
    } finally {
      setWorking("");
    }
  }

  async function applyBulk(kind: "perpanjang-waktu" | "force-submit") {
    if (!eventID) return;
    const query = roomID ? `?room_id=${encodeURIComponent(roomID)}` : "";
    const warning = kind === "force-submit"
      ? `Kumpulkan ujian seluruh peserta${roomID ? " di ruang terpilih" : ""}? Tindakan ini tidak dapat dibatalkan.`
      : `Tambahkan ${minutes} menit untuk seluruh peserta${roomID ? " di ruang terpilih" : ""}?`;
    await runControl(`bulk-${kind}`, `/ujian/${eventID}/pengawas/${kind}${query}`,
      kind === "force-submit" ? undefined : { minutes }, warning);
  }

  const summary = dashboard?.summary;
  const activeParticipants = useMemo(
    () => dashboard?.participants.filter((participant) => participant.status === "mengerjakan") ?? [],
    [dashboard],
  );
  const loggedViolations = dashboard?.violations ?? [];

  return (
    <div className="space-y-6">
      <div className="flex flex-col justify-between gap-4 sm:flex-row sm:items-end">
        <div>
          <Link to="/events" className="mb-3 inline-flex min-h-9 items-center gap-1.5 text-sm font-semibold text-muted hover:text-teal-700">
            <ArrowLeft size={16} /> Kembali ke event
          </Link>
          <p className="text-sm font-semibold text-teal-700">Ruang pengawasan</p>
          <h1 className="mt-1 text-2xl font-extrabold tracking-tight text-ink sm:text-[30px]">
            {dashboard?.event_nama ?? (loading ? "Memuat event..." : "Dashboard pengawas")}
          </h1>
          <p className="mt-2 text-sm text-muted">Pantau kehadiran, progres, dan aktivitas peserta secara realtime.</p>
        </div>
        <button type="button" onClick={() => void reload()} disabled={refreshing} className="secondary-button self-start sm:self-auto">
          <RefreshCw size={16} className={refreshing ? "animate-spin" : ""} /> Perbarui data
        </button>
      </div>

      {error && <div role="alert" className="rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-800">{error}</div>}
      {notice && <div role="status" className="rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-800">{notice}</div>}

      <section className="grid gap-3 sm:grid-cols-2 xl:grid-cols-5" aria-label="Ringkasan peserta">
        {[
          ["Peserta", summary?.total ?? 0, UserRound, "bg-slate-100 text-slate-700"],
          ["Sedang ujian", summary?.active ?? 0, Clock3, "bg-teal-50 text-teal-700"],
          ["Selesai", summary?.done ?? 0, CheckCircle2, "bg-emerald-50 text-emerald-700"],
          ["Diblokir", summary?.blocked ?? 0, Ban, "bg-red-50 text-red-700"],
          ["Pelanggaran", summary?.violations ?? 0, ShieldAlert, "bg-amber-50 text-amber-800"],
        ].map(([label, value, Icon, color]) => {
          const StatIcon = Icon as typeof UserRound;
          return (
            <article key={String(label)} className="rounded-2xl border border-line bg-white p-4 shadow-card">
              <div className="flex items-center justify-between gap-2">
                <p className="text-xs font-semibold text-muted">{String(label)}</p>
                <span className={`grid h-9 w-9 place-items-center rounded-lg ${String(color)}`}><StatIcon size={17} /></span>
              </div>
              <p className="mt-3 text-2xl font-extrabold text-ink">{loading ? "—" : String(value)}</p>
            </article>
          );
        })}
      </section>

      <section className="rounded-2xl border border-line bg-white p-4 shadow-card sm:p-5">
        <div className="flex flex-col gap-4 lg:flex-row lg:items-end lg:justify-between">
          <div className="min-w-[220px]">
            <label htmlFor="room-filter" className="field-label">Filter ruang</label>
            <select id="room-filter" value={roomID} onChange={(event) => setRoomID(event.target.value)} className="field-input mt-2">
              <option value="">Semua ruang</option>
              {summary?.rooms.map((room) => <option key={room.ruang_id} value={room.ruang_id}>{room.ruang_nama} · {room.active} aktif / {room.total}</option>)}
            </select>
          </div>
          <div className="flex flex-wrap items-end gap-2">
            <label className="field-label w-28">Tambah waktu
              <select value={minutes} onChange={(event) => setMinutes(Number(event.target.value))} className="field-input mt-2">
                {[5, 10, 15, 30, 60].map((item) => <option key={item} value={item}>{item} menit</option>)}
              </select>
            </label>
            <button type="button" disabled={Boolean(working)} onClick={() => void applyBulk("perpanjang-waktu")} className="secondary-button">
              {working === "bulk-perpanjang-waktu" ? <LoaderCircle size={16} className="animate-spin" /> : <Clock3 size={16} />}
              Perpanjang
            </button>
            <button type="button" disabled={Boolean(working)} onClick={() => void applyBulk("force-submit")} className="danger-button">
              {working === "bulk-force-submit" ? <LoaderCircle size={16} className="animate-spin" /> : <SendIcon />}
              Force submit
            </button>
          </div>
        </div>
        {summary?.rooms.length ? (
          <div className="mt-5 grid gap-3 sm:grid-cols-2 xl:grid-cols-4">
            {summary.rooms.map((room) => (
              <button key={room.ruang_id} type="button" onClick={() => setRoomID(room.ruang_id === roomID ? "" : room.ruang_id)} className={`cursor-pointer rounded-xl border p-4 text-left transition-colors hover:border-teal-300 ${room.ruang_id === roomID ? "border-teal-500 bg-teal-50" : "border-line bg-canvas"}`}>
                <p className="text-sm font-bold text-ink">{room.ruang_nama}</p>
                <p className="mt-2 text-xs text-muted">{room.active} sedang ujian · {room.done} selesai</p>
                <p className="mt-1 text-xs text-muted">{room.violations} pelanggaran · {room.blocked} diblokir</p>
              </button>
            ))}
          </div>
        ) : null}
      </section>

      <div className="grid gap-5 xl:grid-cols-[minmax(0,1.3fr)_minmax(330px,0.7fr)]">
        <section className="min-w-0 overflow-hidden rounded-2xl border border-line bg-white shadow-card">
          <div className="flex items-center justify-between border-b border-line p-5">
            <div>
              <h2 className="font-extrabold text-ink">Peserta ujian</h2>
              <p className="mt-1 text-xs text-muted">{activeParticipants.length} siswa sedang mengerjakan</p>
            </div>
            <span className={`inline-flex items-center gap-1.5 rounded-full px-3 py-1.5 text-xs font-bold ${connected ? "bg-emerald-50 text-emerald-800" : "bg-amber-50 text-amber-800"}`}>
              {connected ? <Wifi size={14} /> : <WifiOff size={14} />}
              {connected ? "Realtime aktif" : "Menyambung"}
            </span>
          </div>
          {loading && !dashboard ? (
            <div className="grid min-h-48 place-items-center text-sm text-muted"><LoaderCircle size={18} className="animate-spin" /></div>
          ) : !dashboard?.participants.length ? (
            <p className="px-5 py-12 text-center text-sm text-muted">Belum ada peserta pada filter ini.</p>
          ) : (
            <div className="overflow-x-auto">
              <table className="w-full min-w-[700px] text-left text-sm">
                <thead className="bg-canvas text-xs font-bold uppercase tracking-wide text-muted">
                  <tr><th className="px-5 py-3">Nama siswa</th><th className="px-4 py-3">Ruang</th><th className="px-4 py-3">Status</th><th className="px-4 py-3">Koneksi</th><th className="px-4 py-3">Pelanggaran</th><th className="px-5 py-3 text-right">Kontrol</th></tr>
                </thead>
                <tbody className="divide-y divide-line">
                  {dashboard.participants.map((participant) => (
                    <ParticipantRow
                      key={participant.id}
                      eventID={eventID}
                      participant={participant}
                      token={token ?? ""}
                      working={working}
                      setWorking={setWorking}
                      setError={setError}
                      setNotice={setNotice}
                      onRefresh={() => loadDashboard(true)}
                      minutes={minutes}
                    />
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </section>

        <section className="overflow-hidden rounded-2xl border border-line bg-white shadow-card">
          <div className="border-b border-line p-5">
            <h2 className="font-extrabold text-ink">Aktivitas terbaru</h2>
            <p className="mt-1 text-xs text-muted">Log pengawasan dan pelanggaran siswa</p>
          </div>
          <div className="max-h-[560px] divide-y divide-line overflow-y-auto">
            {loggedViolations.length === 0 ? (
              <div className="px-5 py-12 text-center">
                <ShieldCheck size={23} className="mx-auto text-teal-600" />
                <p className="mt-3 text-sm font-semibold text-ink">Belum ada pelanggaran</p>
                <p className="mt-1 text-xs text-muted">Aktivitas peserta akan tampil di sini.</p>
              </div>
            ) : loggedViolations.map((violation) => (
              <div key={violation.id} className="flex gap-3 px-5 py-4">
                <div className={`mt-0.5 grid h-8 w-8 shrink-0 place-items-center rounded-lg ${violation.tipe === "blocked" ? "bg-red-50 text-red-700" : "bg-amber-50 text-amber-800"}`}><ShieldAlert size={16} /></div>
                <div className="min-w-0">
                  <p className="truncate text-sm font-bold text-ink">{violation.event_peserta?.siswa?.user?.nama_lengkap ?? "Peserta ujian"}</p>
                  <p className="mt-1 text-xs text-muted">{violationLabel(violation.tipe)}{violation.durasi_detik ? ` · ${violation.durasi_detik} detik` : ""}</p>
                  <time className="mt-1 block text-[11px] text-slate-400" dateTime={violation.waktu}>{new Date(violation.waktu).toLocaleTimeString("id-ID", { hour: "2-digit", minute: "2-digit" })}</time>
                </div>
              </div>
            ))}
          </div>
        </section>
      </div>
    </div>
  );
}

function ParticipantRow({
  eventID,
  participant,
  token,
  working,
  setWorking,
  setError,
  setNotice,
  onRefresh,
  minutes,
}: {
  eventID: string;
  participant: ProctorParticipant;
  token: string;
  working: string;
  setWorking: (value: string) => void;
  setError: (message: string) => void;
  setNotice: (message: string) => void;
  onRefresh: () => Promise<void>;
  minutes: number;
}) {
  const status = participantStatus(participant.status);
  const name = participant.siswa?.user?.nama_lengkap ?? "Siswa";
  const profileID = participant.siswa?.nis ?? "";

  async function control(action: "blokir" | "buka-blokir" | "force-submit" | "perpanjang-waktu") {
    const labels = {
      blokir: `Blokir ${name}? Siswa tidak dapat melanjutkan ujian sampai blokir dibuka.`,
      "buka-blokir": `Buka blokir ${name}?`,
      "force-submit": `Kumpulkan ujian ${name}? Tindakan ini tidak dapat dibatalkan.`,
      "perpanjang-waktu": `Tambahkan ${minutes} menit untuk ${name}?`,
    };
    if (!window.confirm(labels[action])) return;
    const key = `${participant.id}-${action}`;
    setWorking(key);
    setError("");
    setNotice("");
    try {
      const body = action === "blokir" || action === "buka-blokir"
        ? { reason: action === "blokir" ? "Diblokir oleh pengawas" : "Blokir dibuka oleh pengawas" }
        : action === "perpanjang-waktu" ? { minutes } : undefined;
      await apiRequest(`/ujian/${eventID}/pengawas/peserta/${participant.id}/${action}`, token, {
        method: "POST",
        ...(body ? { body: JSON.stringify(body) } : {}),
      });
      setNotice(`${name}: perintah berhasil dikirim.`);
      await onRefresh();
    } catch (issue) {
      setError(issue instanceof Error ? issue.message : "Kontrol peserta gagal dijalankan.");
    } finally {
      setWorking("");
    }
  }

  return (
    <tr>
      <td className="px-5 py-4">
        <p className="font-bold text-ink">{name}</p>
        <p className="mt-1 text-xs text-muted">{profileID || "Data siswa"}</p>
      </td>
      <td className="px-4 py-4 text-slate-600">{participant.ruang?.nama ?? "—"}</td>
      <td className="px-4 py-4"><span className={`rounded-full px-2.5 py-1 text-xs font-bold ${status.className}`}>{status.label}</span></td>
      <td className="px-4 py-4">
        <span className={`inline-flex items-center gap-1.5 text-xs font-semibold ${participant.online ? "text-emerald-700" : "text-slate-500"}`}>
          <span className={`h-2 w-2 rounded-full ${participant.online ? "bg-emerald-500" : "bg-slate-300"}`} />
          {participant.online ? "Online" : "Offline"}
        </span>
      </td>
      <td className="px-4 py-4"><span className={participant.total_violations ? "font-bold text-amber-800" : "text-slate-500"}>{participant.total_violations}</span></td>
      <td className="px-5 py-4">
        <div className="flex justify-end gap-1">
          {participant.status === "diblokir" ? (
            <button title="Buka blokir" aria-label={`Buka blokir ${name}`} disabled={Boolean(working)} onClick={() => void control("buka-blokir")} className="grid h-9 w-9 cursor-pointer place-items-center rounded-lg text-teal-700 hover:bg-teal-50 disabled:opacity-50">
              {working === `${participant.id}-buka-blokir` ? <LoaderCircle size={16} className="animate-spin" /> : <ShieldCheck size={16} />}
            </button>
          ) : participant.status === "mengerjakan" ? (
            <>
              <button title="Perpanjang waktu" aria-label={`Perpanjang waktu ${name}`} disabled={Boolean(working)} onClick={() => void control("perpanjang-waktu")} className="grid h-9 w-9 cursor-pointer place-items-center rounded-lg text-teal-700 hover:bg-teal-50 disabled:opacity-50">
                {working === `${participant.id}-perpanjang-waktu` ? <LoaderCircle size={16} className="animate-spin" /> : <Clock3 size={16} />}
              </button>
              <button title="Blokir peserta" aria-label={`Blokir ${name}`} disabled={Boolean(working)} onClick={() => void control("blokir")} className="grid h-9 w-9 cursor-pointer place-items-center rounded-lg text-amber-800 hover:bg-amber-50 disabled:opacity-50">
                {working === `${participant.id}-blokir` ? <LoaderCircle size={16} className="animate-spin" /> : <Ban size={16} />}
              </button>
              <button title="Force submit" aria-label={`Kumpulkan ujian ${name}`} disabled={Boolean(working)} onClick={() => void control("force-submit")} className="grid h-9 w-9 cursor-pointer place-items-center rounded-lg text-red-700 hover:bg-red-50 disabled:opacity-50">
                {working === `${participant.id}-force-submit` ? <LoaderCircle size={16} className="animate-spin" /> : <SendIcon />}
              </button>
            </>
          ) : <span className="px-2 text-xs text-slate-400">—</span>}
        </div>
      </td>
    </tr>
  );
}

function SendIcon() {
  return <svg aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" className="h-4 w-4"><path strokeLinecap="round" strokeLinejoin="round" d="m22 2-7 20-4-9-9-4Z" /><path strokeLinecap="round" strokeLinejoin="round" d="M22 2 11 13" /></svg>;
}

function violationLabel(type: string) {
  return {
    tab_leave: "Berpindah tab",
    tab_return: "Kembali ke tab ujian",
    blur: "Jendela kehilangan fokus",
    focus: "Kembali ke jendela ujian",
    blocked: "Akses ujian diblokir",
    unblocked: "Blokir dibuka",
  }[type] ?? type;
}
