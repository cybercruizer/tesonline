import { useCallback, useEffect, useMemo, useState, type FormEvent } from "react";
import { BookOpen, ClipboardList, LoaderCircle, Pencil, Plus, RefreshCw, Trash2 } from "lucide-react";
import { apiRequest, listItems } from "../api";
import { useAuth } from "../auth";

type DataRecord = Record<string, unknown> & { id: string };
type FieldKind = "text" | "number" | "textarea" | "select";
interface FieldDefinition {
  key: string;
  label: string;
  kind?: FieldKind;
  required?: boolean;
  options?: { value: string; label: string }[];
  optionSource?: "jurusan" | "mapel";
}
interface ResourceDefinition {
  id: string;
  title: string;
  endpoint: string;
  fields: FieldDefinition[];
  adminOnly?: boolean;
}

const resources: ResourceDefinition[] = [
  {
    id: "jurusan", title: "Jurusan", endpoint: "/jurusan/",
    fields: [
      { key: "kode", label: "Kode jurusan", required: true },
      { key: "nama", label: "Nama jurusan", required: true },
      { key: "deskripsi", label: "Deskripsi", kind: "textarea" },
    ],
    adminOnly: true,
  },
  {
    id: "kelas", title: "Kelas", endpoint: "/kelas/",
    fields: [
      { key: "nama", label: "Nama kelas", required: true },
      { key: "tingkat", label: "Tingkat", kind: "number", required: true },
      { key: "jurusan_id", label: "Jurusan", kind: "select", optionSource: "jurusan", required: true },
      { key: "kapasitas", label: "Kapasitas", kind: "number" },
    ],
    adminOnly: true,
  },
  {
    id: "mapel", title: "Mata pelajaran", endpoint: "/mapel/",
    fields: [
      { key: "kode", label: "Kode mata pelajaran", required: true },
      { key: "nama", label: "Nama mata pelajaran", required: true },
      { key: "kelompok", label: "Kelompok" },
    ],
    adminOnly: true,
  },
  {
    id: "ruang", title: "Ruang ujian", endpoint: "/ruang/",
    fields: [
      { key: "nama", label: "Nama ruang", required: true },
      { key: "lokasi", label: "Lokasi" },
      { key: "kapasitas", label: "Kapasitas", kind: "number" },
    ],
    adminOnly: true,
  },
  {
    id: "bank-soal", title: "Bank soal", endpoint: "/bank-soal/",
    fields: [
      { key: "mapel_id", label: "Mata pelajaran", kind: "select", optionSource: "mapel", required: true },
      { key: "nama", label: "Nama bank soal", required: true },
      { key: "deskripsi", label: "Deskripsi", kind: "textarea" },
    ],
  },
];

const questionTypes = [
  { value: "pg", label: "Pilihan ganda" },
  { value: "pg_kompleks", label: "Pilihan ganda kompleks" },
  { value: "benar_salah", label: "Benar / salah" },
  { value: "isian", label: "Isian singkat" },
  { value: "essay", label: "Uraian" },
];

export default function DataPage() {
  const { token, user } = useAuth();
  const [selectedID, setSelectedID] = useState("jurusan");
  const [selectedBank, setSelectedBank] = useState("");
  const [records, setRecords] = useState<DataRecord[]>([]);
  const [options, setOptions] = useState<Record<string, DataRecord[]>>({});
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  const [editing, setEditing] = useState<DataRecord | null>(null);
  const [creating, setCreating] = useState(false);
  const [saving, setSaving] = useState(false);
  const [removing, setRemoving] = useState("");

  const isQuestion = selectedID === "soal";
  const selectedResource = resources.find((resource) => resource.id === selectedID);
  const canWrite = Boolean(user && (
    user.role === "admin" ||
    (user.role === "guru" && (selectedID === "bank-soal" || selectedID === "soal"))
  ));
  const endpoint = isQuestion && selectedBank
    ? `/bank-soal/${selectedBank}/soal/`
    : selectedResource?.endpoint ?? "";

  const loadOptions = useCallback(async () => {
    if (!token) return;
    try {
      const [jurusan, mapel, banks] = await Promise.all([
        apiRequest<{ items: DataRecord[] }>("/jurusan/?page=1&limit=100", token),
        apiRequest<{ items: DataRecord[] }>("/mapel/?page=1&limit=100", token),
        apiRequest<{ items: DataRecord[] }>("/bank-soal/?page=1&limit=100", token),
      ]);
      const jurusanItems = listItems(jurusan.items);
      const mapelItems = listItems(mapel.items);
      const bankItems = listItems(banks.items);
      setOptions({ jurusan: jurusanItems, mapel: mapelItems, "bank-soal": bankItems });
      setSelectedBank((current) => current || bankItems[0]?.id || "");
    } catch (issue) {
      setError(issue instanceof Error ? issue.message : "Data referensi gagal dimuat.");
    }
  }, [token]);

  const loadRecords = useCallback(async () => {
    if (!token || !endpoint) {
      setRecords([]);
      setLoading(false);
      return;
    }
    setLoading(true);
    setError("");
    try {
      const page = await apiRequest<{ items: DataRecord[] }>(`${endpoint}?page=1&limit=100`, token);
      setRecords(listItems(page.items));
    } catch (issue) {
      setError(issue instanceof Error ? issue.message : "Data gagal dimuat.");
    } finally {
      setLoading(false);
    }
  }, [endpoint, token]);

  useEffect(() => { void loadOptions(); }, [loadOptions]);

  useEffect(() => { void loadRecords(); }, [loadRecords]);

  const tabs = useMemo(() => [
    ...resources.map(({ id, title }) => ({ id, title })),
    { id: "soal", title: "Soal" },
  ], []);

  function chooseTab(id: string) {
    setSelectedID(id);
    setEditing(null);
    setCreating(false);
    setNotice("");
    if (id === "soal" && !selectedBank) setSelectedBank(options["bank-soal"]?.[0]?.id ?? "");
  }

  function startCreate() {
    setEditing(null);
    setCreating(true);
    setNotice("");
  }

  async function removeRecord(record: DataRecord) {
    if (!token || !window.confirm(`Hapus "${String(record.nama ?? record.konten ?? "data ini")}"? Tindakan ini tidak dapat dibatalkan.`)) return;
    setRemoving(record.id);
    setError("");
    try {
      const path = isQuestion ? `${endpoint}${record.id}` : `${endpoint}${record.id}`;
      await apiRequest(path, token, { method: "DELETE" });
      setNotice("Data berhasil dihapus.");
      await loadRecords();
    } catch (issue) {
      setError(issue instanceof Error ? issue.message : "Data gagal dihapus.");
    } finally {
      setRemoving("");
    }
  }

  async function saveRecord(event: FormEvent<HTMLFormElement>, values: Record<string, string>) {
    event.preventDefault();
    if (!token) return;
    setSaving(true);
    setError("");
    try {
      const body = isQuestion ? questionPayload(values) : {
        ...values,
        ...(values.tingkat ? { tingkat: Number(values.tingkat) } : {}),
        ...(values.kapasitas ? { kapasitas: Number(values.kapasitas) } : {}),
      };
      const path = editing ? `${endpoint}${editing.id}` : endpoint;
      await apiRequest(path, token, {
        method: editing ? "PUT" : "POST",
        body: JSON.stringify(body),
      });
      setNotice(editing ? "Perubahan berhasil disimpan." : "Data berhasil ditambahkan.");
      setEditing(null);
      setCreating(false);
      if (["jurusan", "mapel", "bank-soal"].includes(selectedID)) await loadOptions();
      await loadRecords();
    } catch (issue) {
      setError(issue instanceof Error ? issue.message : "Data gagal disimpan.");
    } finally {
      setSaving(false);
    }
  }

  return (
    <div className="space-y-6">
      <header className="flex flex-col justify-between gap-4 sm:flex-row sm:items-end">
        <div>
          <p className="text-sm font-semibold text-teal-700">Pengelolaan sekolah</p>
          <h1 className="mt-1 text-2xl font-extrabold tracking-tight text-ink sm:text-[30px]">Data master</h1>
          <p className="mt-2 text-sm text-muted">Kelola struktur kelas, mata pelajaran, ruang, bank soal, dan soal ujian.</p>
        </div>
        <div className="flex flex-wrap gap-2">
          <button type="button" onClick={() => void loadRecords()} disabled={loading} className="secondary-button"><RefreshCw size={16} className={loading ? "animate-spin" : ""} /> Perbarui</button>
          {canWrite && !isQuestion && <button type="button" onClick={startCreate} className="primary-button"><Plus size={16} /> Tambah data</button>}
        </div>
      </header>

      <div className="flex gap-2 overflow-x-auto pb-1" role="tablist" aria-label="Jenis data master">
        {tabs.map((tab) => (
          <button key={tab.id} role="tab" aria-selected={selectedID === tab.id} type="button" onClick={() => chooseTab(tab.id)} className={`min-h-11 shrink-0 cursor-pointer rounded-xl px-4 text-sm font-bold transition-colors ${selectedID === tab.id ? "bg-teal-600 text-white" : "border border-line bg-white text-slate-600 hover:bg-slate-50"}`}>
            {tab.title}
          </button>
        ))}
      </div>

      {isQuestion && (
        <label className="field-label max-w-lg">Pilih bank soal
          <select value={selectedBank} onChange={(event) => setSelectedBank(event.target.value)} className="field-input mt-2">
            <option value="">Pilih bank soal</option>
            {(options["bank-soal"] ?? []).map((bank) => <option key={bank.id} value={bank.id}>{String(bank.nama)}</option>)}
          </select>
        </label>
      )}
      {error && <div role="alert" className="rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-800">{error}</div>}
      {notice && <div role="status" className="rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-800">{notice}</div>}

      {canWrite && (creating || editing) && (
        <ResourceForm
          key={`${selectedID}-${editing?.id ?? "new"}`}
          resource={selectedResource}
          isQuestion={isQuestion}
          options={options}
          existing={editing}
          saving={saving}
          onCancel={() => { setCreating(false); setEditing(null); }}
          onSubmit={(event, values) => void saveRecord(event, values)}
        />
      )}

      <section className="overflow-hidden rounded-2xl border border-line bg-white shadow-card">
        <div className="flex items-center justify-between border-b border-line px-5 py-4">
          <div className="flex items-center gap-3">
            <div className="grid h-9 w-9 place-items-center rounded-lg bg-teal-50 text-teal-700">{isQuestion ? <BookOpen size={17} /> : <ClipboardList size={17} />}</div>
            <div>
              <h2 className="text-sm font-extrabold text-ink">{tabs.find((tab) => tab.id === selectedID)?.title}</h2>
              <p className="text-xs text-muted">{records.length} data</p>
            </div>
          </div>
          {isQuestion && canWrite && (
            <button type="button" disabled={!selectedBank} onClick={startCreate} className="primary-button"><Plus size={16} /> Tambah soal</button>
          )}
        </div>
        {loading ? (
          <div className="grid min-h-44 place-items-center text-muted"><LoaderCircle size={20} className="animate-spin" /></div>
        ) : !records.length ? (
          <div className="px-5 py-14 text-center">
            <p className="font-bold text-ink">Belum ada data</p>
            <p className="mt-1 text-sm text-muted">{isQuestion && !selectedBank ? "Pilih atau buat bank soal terlebih dahulu." : "Tambahkan data pertama untuk mulai mengelola ujian."}</p>
          </div>
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full min-w-[620px] text-left text-sm">
              <thead className="bg-canvas text-xs font-bold uppercase tracking-wide text-muted">
                <tr>
                  <th className="px-5 py-3">Nama / konten</th>
                  <th className="px-4 py-3">{isQuestion ? "Tipe" : "Kode / detail"}</th>
                  <th className="px-4 py-3">Identitas</th>
                  <th className="px-5 py-3 text-right">Aksi</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-line">
                {records.map((record) => (
                  <tr key={record.id}>
                    <td className="max-w-[420px] px-5 py-4">
                      <p className="line-clamp-2 font-semibold text-ink">{String(record.nama ?? record.konten ?? "Tanpa nama")}</p>
                      <p className="mt-1 text-xs text-muted">{String(record.deskripsi ?? record.kelompok ?? record.tingkat_kesulitan ?? "")}</p>
                    </td>
                    <td className="px-4 py-4 text-slate-600">{String(record.tipe ?? record.kode ?? record.tingkat ?? record.lokasi ?? "")}</td>
                    <td className="px-4 py-4 font-mono text-[11px] text-slate-500">{record.id}</td>
                    <td className="px-5 py-4">
                      <div className="flex justify-end gap-1">
                        {canWrite && (
                          <button type="button" onClick={() => { setEditing(record); setCreating(false); }} aria-label="Ubah data" className="grid h-9 w-9 cursor-pointer place-items-center rounded-lg text-slate-600 hover:bg-slate-100"><Pencil size={16} /></button>
                        )}
                        {canWrite && (
                          <button type="button" disabled={removing === record.id} onClick={() => void removeRecord(record)} aria-label="Hapus data" className="grid h-9 w-9 cursor-pointer place-items-center rounded-lg text-red-700 hover:bg-red-50 disabled:opacity-50">
                            {removing === record.id ? <LoaderCircle size={16} className="animate-spin" /> : <Trash2 size={16} />}
                          </button>
                        )}
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </section>
    </div>
  );
}

function ResourceForm({
  resource,
  isQuestion,
  options,
  existing,
  saving,
  onCancel,
  onSubmit,
}: {
  resource: ResourceDefinition | undefined;
  isQuestion: boolean;
  options: Record<string, DataRecord[]>;
  existing: DataRecord | null;
  saving: boolean;
  onCancel: () => void;
  onSubmit: (event: FormEvent<HTMLFormElement>, values: Record<string, string>) => void;
}) {
  const fields: FieldDefinition[] = isQuestion
    ? [
        { key: "tipe", label: "Tipe soal", kind: "select", required: true, options: questionTypes },
        { key: "konten", label: "Pertanyaan", kind: "textarea", required: true },
        { key: "tingkat_kesulitan", label: "Tingkat kesulitan", kind: "select", options: ["mudah", "sedang", "sulit"].map((item) => ({ value: item, label: item })) },
        { key: "bobot_poin", label: "Bobot poin", kind: "number" },
        { key: "tags", label: "Tag" },
        { key: "options_text", label: "Pilihan jawaban (satu opsi per baris)", kind: "textarea" },
        { key: "correct_options", label: "Nomor opsi yang benar (contoh: 1 atau 1,3)" },
      ]
    : resource?.fields ?? [];

  const initialValues = () => {
    const values: Record<string, string> = {};
    for (const field of fields) {
      const current = existing?.[field.key];
      values[field.key] = current === undefined || current === null ? "" : String(current);
    }
    if (isQuestion && existing) {
      const optionsList = Array.isArray(existing.opsi) ? existing.opsi as DataRecord[] : [];
      values.options_text = optionsList.map((item) => String(item.konten ?? "")).join("\n");
      values.correct_options = optionsList.map((item, index) => item.is_correct ? String(index + 1) : "").filter(Boolean).join(",");
    }
    return values;
  };
  const [values, setValues] = useState<Record<string, string>>(initialValues);
  const selectedType = values.tipe ?? "pg";
  const optionsRequired = isQuestion && ["pg", "pg_kompleks", "benar_salah"].includes(selectedType);

  function update(key: string, value: string) {
    setValues((current) => ({ ...current, [key]: value }));
  }

  return (
    <form onSubmit={(event) => onSubmit(event, values)} className="rounded-2xl border border-line bg-white p-5 shadow-card sm:p-7">
      <div className="mb-5">
        <h2 className="font-extrabold text-ink">{existing ? "Ubah data" : `Tambah ${isQuestion ? "soal" : resource?.title.toLowerCase()}`}</h2>
        <p className="mt-1 text-xs text-muted">Isi informasi dengan benar sebelum menyimpan.</p>
      </div>
      <div className="grid gap-4 md:grid-cols-2">
        {fields.map((field) => {
          if (field.key === "options_text" || field.key === "correct_options") {
            return optionsRequired ? (
              <label key={field.key} className={`field-label ${field.kind === "textarea" ? "md:col-span-2" : ""}`}>
                {field.label}
                {field.kind === "textarea" ? (
                  <textarea rows={4} value={values[field.key] ?? ""} onChange={(event) => update(field.key, event.target.value)} required={optionsRequired} className="field-input mt-2 resize-y" placeholder={"Pilihan A\nPilihan B\nPilihan C\nPilihan D"} />
                ) : (
                  <input value={values[field.key] ?? ""} onChange={(event) => update(field.key, event.target.value)} required={optionsRequired} className="field-input mt-2" placeholder="Nomor opsi" />
                )}
              </label>
            ) : null;
          }
          const selectOptions: { value: string; label: string }[] = field.optionSource
            ? (options[field.optionSource] ?? []).map((option) => ({
                value: option.id,
                label: String(option.nama ?? option.kode ?? option.id),
              }))
            : field.options ?? [];
          return (
            <label key={field.key} className={`field-label ${field.kind === "textarea" ? "md:col-span-2" : ""}`}>
              {field.label}
              {field.kind === "textarea" ? (
                <textarea rows={4} required={field.required} value={values[field.key] ?? ""} onChange={(event) => update(field.key, event.target.value)} className="field-input mt-2 resize-y" />
              ) : field.kind === "select" ? (
                <select required={field.required} value={values[field.key] ?? ""} onChange={(event) => update(field.key, event.target.value)} className="field-input mt-2">
                  <option value="">Pilih {field.label.toLowerCase()}</option>
                  {selectOptions.map((option) => <option key={option.value} value={option.value}>{option.label}</option>)}
                </select>
              ) : (
                <input type={field.kind === "number" ? "number" : "text"} min={field.kind === "number" ? 1 : undefined} required={field.required} value={values[field.key] ?? ""} onChange={(event) => update(field.key, event.target.value)} className="field-input mt-2" />
              )}
            </label>
          );
        })}
      </div>
      {isQuestion && optionsRequired && <p className="mt-3 text-xs leading-5 text-muted">Untuk pilihan ganda, tentukan indeks jawaban yang benar mulai dari 1. Pilihan ganda kompleks mendukung lebih dari satu indeks.</p>}
      <div className="mt-5 flex flex-col-reverse justify-end gap-2 border-t border-line pt-4 sm:flex-row">
        <button type="button" onClick={onCancel} className="secondary-button justify-center">Batal</button>
        <button type="submit" disabled={saving} className="primary-button justify-center">
          {saving && <LoaderCircle size={16} className="animate-spin" />}
          {saving ? "Menyimpan..." : "Simpan"}
        </button>
      </div>
    </form>
  );
}

function questionPayload(values: Record<string, string>) {
  const optionsText = values.options_text ?? "";
  const choices = optionsText.split("\n").map((item) => item.trim()).filter(Boolean);
  const correct = new Set((values.correct_options ?? "").split(",").map((item) => Number(item.trim())).filter((item) => Number.isInteger(item) && item > 0));
  const options = choices.map((konten, index) => ({
    konten,
    urutan: index + 1,
    is_correct: correct.has(index + 1),
  }));
  return {
    tipe: values.tipe,
    konten: values.konten,
    tingkat_kesulitan: values.tingkat_kesulitan || "sedang",
    bobot_poin: Number(values.bobot_poin || 10),
    tags: values.tags,
    ...(options.length ? { opsi: options } : {}),
  };
}
