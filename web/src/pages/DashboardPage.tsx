import { useCallback, useEffect, useMemo, useState, type FormEvent } from "react";
import {
  ArrowUpRight,
  BookOpen,
  CalendarDays,
  CheckCircle2,
  Clock3,
  LoaderCircle,
  Plus,
  RefreshCw,
  ShieldAlert,
  Users,
} from "lucide-react";
import { Link, useLocation, useNavigate } from "react-router-dom";
import { apiRequest, listItems, type ExamEvent } from "../api";
import { useAuth } from "../auth";

interface PageItems<T> {
  items: T[];
}
interface NamedOption {
  id: string;
  nama: string;
  nama_lengkap?: string;
  kode?: string;
  mapel_id?: string;
  user?: { nama_lengkap: string };
  guru_profile?: { id: string };
}
interface EventForStudent extends ExamEvent {
  mapel?: { nama: string };
  bank_soal?: { nama: string };
  pesertas?: { status: string; waktu_mulai?: string; waktu_selesai?: string }[];
}

function getLocalDateTime(hoursFromNow: number) {
  const date = new Date(Date.now() + hoursFromNow * 60 * 60 * 1000);
  date.setMinutes(date.getMinutes() - date.getTimezoneOffset());
  return date.toISOString().slice(0, 16);
}

function statusName(status: string) {
  return {
    draft: "Draft",
    scheduled: "Terjadwal",
    active: "Berlangsung",
    completed: "Selesai",
    graded: "Dinilai",
    belum_mulai: "Belum dimulai",
    mengerjakan: "Sedang dikerjakan",
    selesai: "Selesai",
    diblokir: "Diblokir",
  }[status] ?? status;
}

function statusStyle(status: string) {
  if (status === "active" || status === "mengerjakan") return "bg-teal-50 text-teal-800";
  if (status === "completed" || status === "graded" || status === "selesai") return "bg-slate-100 text-slate-700";
  if (status === "diblokir") return "bg-red-50 text-red-700";
  return "bg-amber-50 text-amber-800";
}

export default function DashboardPage() {
  const { user, token } = useAuth();
  const [events, setEvents] = useState<EventForStudent[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [creating, setCreating] = useState(false);
  const [createError, setCreateError] = useState("");
  const [success, setSuccess] = useState("");
  const location = useLocation();

  const loadEvents = useCallback(async () => {
    if (!token || !user) return;
    setLoading(true);
    setError("");
    try {
      if (user.role === "siswa") {
        setEvents(listItems(await apiRequest<EventForStudent[]>("/siswa/ujian/", token)));
      } else {
        const page = await apiRequest<{ items: EventForStudent[] }>("/ujian/?page=1&limit=100", token);
        setEvents(listItems(page.items));
      }
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Daftar ujian gagal dimuat.");
    } finally {
      setLoading(false);
    }
  }, [token, user]);

  useEffect(() => {
    void loadEvents();
  }, [loadEvents]);

  const stats = useMemo(() => ({
    total: events.length,
    active: events.filter((event) => event.status === "active").length,
    planned: events.filter((event) => event.status === "scheduled" || event.status === "draft").length,
    complete: events.filter((event) => event.status === "completed" || event.status === "graded").length,
  }), [events]);

  const startCreate = location.pathname === "/events";
  const greeting = user?.nama_lengkap?.split(" ")[0] ?? "Pengguna";

  return (
    <div className="space-y-7">
      <div className="flex flex-col justify-between gap-4 sm:flex-row sm:items-end">
        <div>
          <p className="mb-2 text-sm font-semibold text-teal-700">Selamat datang kembali, {greeting}</p>
          <h1 className="text-2xl font-extrabold tracking-tight text-ink sm:text-[30px]">
            {user?.role === "siswa" ? "Ruang ujian saya" : startCreate ? "Event ujian" : "Ringkasan aktivitas"}
          </h1>
          <p className="mt-2 max-w-2xl text-sm leading-6 text-muted">
            {user?.role === "siswa"
              ? "Pantau jadwal dan lanjutkan ujian Anda dengan tenang."
              : "Pantau ujian yang sedang berjalan dan kelola jadwal sekolah."}
          </p>
        </div>
        <div className="flex gap-2">
          <button onClick={() => void loadEvents()} type="button" className="secondary-button" disabled={loading}>
            <RefreshCw size={16} className={loading ? "animate-spin" : ""} />
            Perbarui
          </button>
          {user?.role !== "siswa" && startCreate && (
            <button type="button" onClick={() => setCreating((value) => !value)} className="primary-button">
              <Plus size={17} />
              Buat event
            </button>
          )}
        </div>
      </div>

      {user?.role !== "siswa" && (
        <section className="grid gap-3 sm:grid-cols-2 xl:grid-cols-4" aria-label="Ringkasan event">
          {[
            { label: "Total event", value: stats.total, icon: BookOpen, color: "bg-slate-100 text-slate-700" },
            { label: "Sedang berlangsung", value: stats.active, icon: ShieldAlert, color: "bg-teal-50 text-teal-700" },
            { label: "Terjadwal / draft", value: stats.planned, icon: CalendarDays, color: "bg-blue-50 text-blue-700" },
            { label: "Selesai", value: stats.complete, icon: CheckCircle2, color: "bg-emerald-50 text-emerald-700" },
          ].map(({ label, value, icon: Icon, color }) => (
            <article key={label} className="rounded-2xl border border-line bg-white p-5 shadow-card">
              <div className="flex items-start justify-between">
                <p className="text-sm font-semibold text-muted">{label}</p>
                <span className={`grid h-10 w-10 place-items-center rounded-xl ${color}`}><Icon size={19} /></span>
              </div>
              <p className="mt-4 text-3xl font-extrabold tracking-tight text-ink">{loading ? "—" : value}</p>
            </article>
          ))}
        </section>
      )}

      {creating && user?.role !== "siswa" && (
        <CreateEventForm
          token={token ?? ""}
          onClose={() => setCreating(false)}
          onCreated={() => {
            setCreating(false);
            setSuccess("Event ujian berhasil dibuat.");
            void loadEvents();
          }}
          error={createError}
          setError={setCreateError}
        />
      )}

      {success && (
        <div role="status" className="flex items-center justify-between rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm font-semibold text-emerald-800">
          {success}
          <button type="button" aria-label="Tutup notifikasi" onClick={() => setSuccess("")} className="cursor-pointer px-2 text-emerald-800">Tutup</button>
        </div>
      )}

      {user?.role !== "siswa" && !startCreate && (
        <div className="flex items-center justify-between rounded-2xl bg-teal-900 px-5 py-5 text-white sm:px-7">
          <div className="flex items-start gap-4">
            <div className="hidden h-11 w-11 shrink-0 place-items-center rounded-xl bg-white/10 sm:grid"><Users size={20} /></div>
            <div>
              <p className="font-bold">Siapkan sesi ujian berikutnya</p>
              <p className="mt-1 text-sm leading-5 text-teal-100">Buat event, tetapkan kelas dan pengawas, lalu pantau jalannya ujian.</p>
            </div>
          </div>
          <Link to="/events" className="ml-3 flex min-h-11 shrink-0 items-center gap-2 rounded-xl bg-white px-4 text-sm font-bold text-teal-800 transition-colors hover:bg-teal-50">
            Kelola event <ArrowUpRight size={16} />
          </Link>
        </div>
      )}

      {error && <ErrorBanner message={error} retry={() => void loadEvents()} />}
      <section>
        <div className="mb-4 flex items-center justify-between">
          <div>
            <h2 className="text-lg font-extrabold text-ink">{user?.role === "siswa" ? "Daftar ujian" : "Event terbaru"}</h2>
            <p className="mt-1 text-sm text-muted">{user?.role === "siswa" ? "Ujian yang ditugaskan kepada Anda." : "Pilih event untuk melihat detail dan pengawasan."}</p>
          </div>
          <span className="rounded-full bg-white px-3 py-1.5 text-xs font-bold text-slate-600">{events.length} event</span>
        </div>
        {loading ? (
          <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
            {[1, 2, 3].map((item) => <div key={item} className="h-52 animate-pulse rounded-2xl border border-line bg-white" />)}
          </div>
        ) : !error && events.length === 0 ? (
          <div className="rounded-2xl border border-dashed border-slate-300 bg-white px-6 py-14 text-center">
            <div className="mx-auto grid h-12 w-12 place-items-center rounded-2xl bg-teal-50 text-teal-700"><BookOpen size={22} /></div>
            <p className="mt-4 font-bold text-ink">{user?.role === "siswa" ? "Belum ada ujian untuk Anda" : "Belum ada event ujian"}</p>
            <p className="mt-1 text-sm text-muted">{user?.role === "siswa" ? "Ujian akan muncul di sini setelah sekolah menugaskan Anda." : "Mulai dengan membuat event ujian baru."}</p>
          </div>
        ) : (
          <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
            {events.map((event) => (
              <EventCard key={event.id} event={event} student={user?.role === "siswa"} token={token ?? ""} onUpdated={loadEvents} />
            ))}
          </div>
        )}
      </section>
    </div>
  );
}

function EventCard({ event, student, token, onUpdated }: {
  event: EventForStudent;
  student: boolean;
  token: string;
  onUpdated: () => Promise<void>;
}) {
  const navigate = useNavigate();
  const [working, setWorking] = useState(false);
  const [error, setError] = useState("");
  const participantStatus = event.pesertas?.[0]?.status;
  const status = participantStatus ?? event.status;
  const canStart = student && (status === "belum_mulai" || status === "mengerjakan");
  const canViewResult = student && event.tampilkan_hasil &&
    (status === "selesai" || status === "diblokir" && Boolean(event.pesertas?.[0]?.waktu_selesai));

  async function activate() {
    setWorking(true);
    setError("");
    try {
      await apiRequest(`/ujian/${event.id}/activate`, token, { method: "POST" });
      await onUpdated();
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Event gagal diaktifkan.");
    } finally {
      setWorking(false);
    }
  }

  async function startExam() {
    setWorking(true);
    setError("");
    try {
      await apiRequest(`/siswa/ujian/${event.id}/mulai`, token, { method: "POST" });
      navigate(`/exam/${event.id}`);
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Ujian gagal dimulai.");
      setWorking(false);
    }
  }

  return (
    <article className="flex min-h-[220px] flex-col rounded-2xl border border-line bg-white p-5 shadow-card transition-shadow hover:shadow-lg">
      <div className="flex items-start justify-between gap-3">
        <div className="grid h-11 w-11 shrink-0 place-items-center rounded-xl bg-teal-50 text-teal-700"><BookOpen size={20} /></div>
        <span className={`rounded-full px-3 py-1.5 text-xs font-bold ${statusStyle(status)}`}>{statusName(status)}</span>
      </div>
      <h3 className="mt-4 line-clamp-2 text-base font-extrabold text-ink">{event.nama}</h3>
      <p className="mt-1 text-sm text-muted">{event.mapel?.nama ?? `Mapel ${event.mapel_id}`}</p>
      <div className="mt-4 flex flex-wrap gap-x-4 gap-y-2 border-t border-line pt-4 text-xs font-medium text-slate-600">
        <span className="inline-flex items-center gap-1.5"><CalendarDays size={14} />{new Date(event.jadwal_mulai).toLocaleDateString("id-ID", { dateStyle: "medium" })}</span>
        <span className="inline-flex items-center gap-1.5"><Clock3 size={14} />{event.durasi_menit} menit</span>
      </div>
      {error && <p role="alert" className="mt-3 text-xs font-medium text-red-700">{error}</p>}
      <div className="mt-auto flex gap-2 pt-4">
        {student ? (
          canStart ? (
            <button type="button" onClick={() => void startExam()} disabled={working} className="primary-button w-full">
              {working ? <LoaderCircle size={16} className="animate-spin" /> : <ArrowUpRight size={16} />}
              {status === "mengerjakan" ? "Lanjutkan ujian" : "Mulai ujian"}
            </button>
          ) : canViewResult ? (
            <Link to={`/result/${event.id}`} className="primary-button w-full justify-center"><CheckCircle2 size={16} /> Lihat hasil</Link>
          ) : <span className="text-xs font-medium text-muted">{status === "diblokir" ? "Hubungi pengawas untuk bantuan." : "Hasil belum tersedia."}</span>
        ) : (
          <>
            <Link to={`/ujian/${event.id}/pengawas`} className="secondary-button flex-1 justify-center"><ShieldAlert size={16} /> Pantau</Link>
            {(event.status === "draft" || event.status === "scheduled") && (
              <button type="button" onClick={() => void activate()} disabled={working} className="primary-button flex-1 justify-center">
                {working ? <LoaderCircle size={16} className="animate-spin" /> : null}
                Aktifkan
              </button>
            )}
          </>
        )}
      </div>
    </article>
  );
}

function CreateEventForm({
  token,
  onClose,
  onCreated,
  error,
  setError,
}: {
  token: string;
  onClose: () => void;
  onCreated: () => void;
  error: string;
  setError: (message: string) => void;
}) {
  const [mapels, setMapels] = useState<NamedOption[]>([]);
  const [banks, setBanks] = useState<NamedOption[]>([]);
  const [classes, setClasses] = useState<NamedOption[]>([]);
  const [rooms, setRooms] = useState<NamedOption[]>([]);
  const [teachers, setTeachers] = useState<NamedOption[]>([]);
  const [loadingOptions, setLoadingOptions] = useState(true);
  const [saving, setSaving] = useState(false);
  const [form, setForm] = useState({
    nama: "",
    mapel_id: "",
    bank_soal_id: "",
    jumlah_soal: 10,
    durasi_menit: 60,
    jadwal_mulai: getLocalDateTime(1),
    jadwal_selesai: getLocalDateTime(2),
    toleransi_tab_switch: 3,
    kelas: [] as string[],
    pengawas: [] as string[],
    ruang_id: "",
    tampilkan_hasil: false,
  });

  useEffect(() => {
    let active = true;
    Promise.all([
      apiRequest<PageItems<NamedOption>>("/mapel/?page=1&limit=100", token),
      apiRequest<PageItems<NamedOption>>("/bank-soal/?page=1&limit=100", token),
      apiRequest<PageItems<NamedOption>>("/kelas/?page=1&limit=100", token),
      apiRequest<PageItems<NamedOption>>("/users/guru?page=1&limit=100", token),
      apiRequest<PageItems<NamedOption>>("/ruang/?page=1&limit=100", token),
    ]).then(([mapelPage, bankPage, classPage, teacherPage, roomPage]) => {
      if (!active) return;
      const mapelItems = listItems(mapelPage.items);
      setMapels(mapelItems);
      setBanks(listItems(bankPage.items));
      setClasses(listItems(classPage.items));
      setTeachers(listItems(teacherPage.items));
      setRooms(listItems(roomPage.items));
      setForm((current) => ({ ...current, mapel_id: mapelItems[0]?.id ?? "" }));
    }).catch((reason: unknown) => {
      if (active) setError(reason instanceof Error ? reason.message : "Data pendukung event gagal dimuat.");
    }).finally(() => {
      if (active) setLoadingOptions(false);
    });
    return () => { active = false; };
  }, [setError, token]);

  const eligibleBanks = banks.filter((bank) => !form.mapel_id || bank.mapel_id === form.mapel_id);
  useEffect(() => {
    if (!eligibleBanks.some((bank) => bank.id === form.bank_soal_id)) {
      setForm((current) => ({ ...current, bank_soal_id: eligibleBanks[0]?.id ?? "" }));
    }
  }, [eligibleBanks, form.bank_soal_id]);

  function toggle(field: "kelas" | "pengawas", id: string) {
    setForm((current) => ({
      ...current,
      [field]: current[field].includes(id)
        ? current[field].filter((value) => value !== id)
        : [...current[field], id],
    }));
  }

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError("");
    if (form.kelas.length === 0 || form.pengawas.length === 0) {
      setError("Pilih setidaknya satu kelas dan satu pengawas untuk event ini.");
      return;
    }
    setSaving(true);
    try {
      const body = {
        ...form,
        jumlah_soal: Number(form.jumlah_soal),
        durasi_menit: Number(form.durasi_menit),
        toleransi_tab_switch: Number(form.toleransi_tab_switch),
        jadwal_mulai: new Date(form.jadwal_mulai).toISOString(),
        jadwal_selesai: new Date(form.jadwal_selesai).toISOString(),
        kelas: form.kelas.map((kelas_id) => ({
          kelas_id,
          ...(form.ruang_id ? { ruang_id: form.ruang_id } : {}),
        })),
        pengawas: form.pengawas.map((id) => {
          const teacher = teachers.find((item) => item.id === id);
          return {
            guru_id: teacher?.guru_profile?.id ?? id,
            ...(form.ruang_id ? { ruang_id: form.ruang_id } : {}),
          };
        }),
      };
      await apiRequest("/ujian/", token, { method: "POST", body: JSON.stringify(body) });
      onCreated();
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Event gagal dibuat.");
    } finally {
      setSaving(false);
    }
  }

  return (
    <section className="rounded-2xl border border-line bg-white p-5 shadow-card sm:p-7">
      <div className="mb-6 flex items-start justify-between gap-4">
        <div>
          <h2 className="text-lg font-extrabold text-ink">Buat event ujian</h2>
          <p className="mt-1 text-sm text-muted">Atur jadwal, bank soal, kelas, dan pengawas.</p>
        </div>
        <button type="button" onClick={onClose} className="secondary-button">Tutup</button>
      </div>
      {loadingOptions ? (
        <p className="flex items-center gap-2 text-sm text-muted"><LoaderCircle size={17} className="animate-spin" /> Menyiapkan data pilihan...</p>
      ) : (
        <form onSubmit={submit} className="space-y-5">
          {error && <p role="alert" className="rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-800">{error}</p>}
          <div className="grid gap-4 md:grid-cols-2">
            <label className="field-label md:col-span-2">Nama ujian
              <input required maxLength={150} value={form.nama} onChange={(event) => setForm({ ...form, nama: event.target.value })} className="field-input" placeholder="Contoh: Penilaian Akhir Semester" />
            </label>
            <label className="field-label">Mata pelajaran
              <select required value={form.mapel_id} onChange={(event) => setForm({ ...form, mapel_id: event.target.value })} className="field-input">
                <option value="">Pilih mata pelajaran</option>
                {mapels.map((mapel) => <option key={mapel.id} value={mapel.id}>{mapel.nama}</option>)}
              </select>
            </label>
            <label className="field-label">Bank soal
              <select required value={form.bank_soal_id} onChange={(event) => setForm({ ...form, bank_soal_id: event.target.value })} className="field-input">
                <option value="">Pilih bank soal</option>
                {eligibleBanks.map((bank) => <option key={bank.id} value={bank.id}>{bank.nama}</option>)}
              </select>
            </label>
            <label className="field-label">Jumlah soal
              <input required type="number" min={1} value={form.jumlah_soal} onChange={(event) => setForm({ ...form, jumlah_soal: Number(event.target.value) })} className="field-input" />
            </label>
            <label className="field-label">Durasi (menit)
              <input required type="number" min={1} value={form.durasi_menit} onChange={(event) => setForm({ ...form, durasi_menit: Number(event.target.value) })} className="field-input" />
            </label>
            <label className="field-label">Mulai
              <input required type="datetime-local" value={form.jadwal_mulai} onChange={(event) => setForm({ ...form, jadwal_mulai: event.target.value })} className="field-input" />
            </label>
            <label className="field-label">Selesai
              <input required type="datetime-local" value={form.jadwal_selesai} onChange={(event) => setForm({ ...form, jadwal_selesai: event.target.value })} className="field-input" />
            </label>
            <label className="field-label">Toleransi pindah tab
              <input required type="number" min={0} max={20} value={form.toleransi_tab_switch} onChange={(event) => setForm({ ...form, toleransi_tab_switch: Number(event.target.value) })} className="field-input" />
            </label>
            <label className="field-label">Ruang ujian
              <select value={form.ruang_id} onChange={(event) => setForm({ ...form, ruang_id: event.target.value })} className="field-input">
                <option value="">Tanpa ruang khusus</option>
                {rooms.map((room) => <option key={room.id} value={room.id}>{room.nama}</option>)}
              </select>
            </label>
            <label className="flex min-h-11 items-center gap-3 self-end rounded-xl border border-line px-3 text-sm font-semibold text-ink">
              <input type="checkbox" checked={form.tampilkan_hasil} onChange={(event) => setForm({ ...form, tampilkan_hasil: event.target.checked })} className="h-4 w-4 accent-teal-600" />
              Tampilkan hasil untuk siswa
            </label>
          </div>
          <div className="grid gap-5 md:grid-cols-2">
            <fieldset className="rounded-xl border border-line p-4">
              <legend className="px-1 text-sm font-bold text-ink">Kelas peserta</legend>
              <div className="mt-2 max-h-40 space-y-2 overflow-auto">
                {classes.map((kelas) => <label key={kelas.id} className="flex min-h-9 cursor-pointer items-center gap-2 text-sm text-slate-700">
                  <input type="checkbox" checked={form.kelas.includes(kelas.id)} onChange={() => toggle("kelas", kelas.id)} className="h-4 w-4 accent-teal-600" />
                  {kelas.nama}
                </label>)}
                {classes.length === 0 && <p className="text-sm text-muted">Buat data kelas lebih dahulu.</p>}
              </div>
            </fieldset>
            <fieldset className="rounded-xl border border-line p-4">
              <legend className="px-1 text-sm font-bold text-ink">Pengawas</legend>
              <div className="mt-2 max-h-40 space-y-2 overflow-auto">
                {teachers.map((teacher) => <label key={teacher.id} className="flex min-h-9 cursor-pointer items-center gap-2 text-sm text-slate-700">
                  <input type="checkbox" checked={form.pengawas.includes(teacher.id)} onChange={() => toggle("pengawas", teacher.id)} className="h-4 w-4 accent-teal-600" />
                  {teacher.nama_lengkap ?? teacher.user?.nama_lengkap ?? teacher.nama ?? teacher.id}
                </label>)}
                {teachers.length === 0 && <p className="text-sm text-muted">Buat akun guru lebih dahulu.</p>}
              </div>
            </fieldset>
          </div>
          <div className="flex flex-col-reverse justify-end gap-2 border-t border-line pt-4 sm:flex-row">
            <button type="button" onClick={onClose} className="secondary-button justify-center">Batal</button>
            <button type="submit" disabled={saving || !form.bank_soal_id} className="primary-button justify-center">
              {saving && <LoaderCircle size={16} className="animate-spin" />}
              Simpan event
            </button>
          </div>
        </form>
      )}
    </section>
  );
}

function ErrorBanner({ message, retry }: { message: string; retry: () => void }) {
  return (
    <div role="alert" className="flex flex-col gap-3 rounded-xl border border-red-200 bg-red-50 p-4 text-sm text-red-800 sm:flex-row sm:items-center sm:justify-between">
      <span>{message}</span>
      <button type="button" onClick={retry} className="min-h-10 rounded-lg border border-red-300 px-3 font-semibold hover:bg-white">Coba lagi</button>
    </div>
  );
}
