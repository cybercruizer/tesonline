export const API_BASE_URL =
  import.meta.env.VITE_API_URL ?? "http://localhost:8080/api/v1";

export type Role = "admin" | "guru" | "siswa";

export interface User {
  id: string;
  username: string;
  nama_lengkap: string;
  role: Role;
  foto_url?: string;
}

export interface ApiEnvelope<T> {
  success: boolean;
  message: string;
  data: T;
  errors?: unknown;
}

export function listItems<T>(items: T[] | null | undefined): T[] {
  return Array.isArray(items) ? items : [];
}

export class ApiError extends Error {
  status: number;

  constructor(message: string, status: number) {
    super(message);
    this.name = "ApiError";
    this.status = status;
  }
}

export async function apiRequest<T>(
  path: string,
  token?: string,
  init: RequestInit = {},
): Promise<T> {
  const headers = new Headers(init.headers);
  if (init.body && !headers.has("Content-Type")) {
    headers.set("Content-Type", "application/json");
  }
  if (token) headers.set("Authorization", `Bearer ${token}`);

  let response: Response;
  try {
    response = await fetch(`${API_BASE_URL}${path}`, { ...init, headers });
  } catch {
    throw new ApiError("Server tidak dapat dijangkau. Periksa koneksi Anda.", 0);
  }

  const payload = (await response.json().catch(() => null)) as
    | ApiEnvelope<T>
    | null;
  if (!response.ok || !payload?.success) {
    throw new ApiError(
      payload?.message ?? "Permintaan gagal. Silakan coba kembali.",
      response.status,
    );
  }
  return payload.data;
}

export function socketUrl(eventID: string, token: string): string {
  const base = new URL(API_BASE_URL);
  base.protocol = base.protocol === "https:" ? "wss:" : "ws:";
  base.pathname = `${base.pathname.replace(/\/$/, "")}/ws/exam/${encodeURIComponent(eventID)}`;
  base.search = new URLSearchParams({ token }).toString();
  return base.toString();
}

export interface ExamEvent {
  id: string;
  nama: string;
  status: "draft" | "scheduled" | "active" | "completed" | "graded";
  mapel_id: string;
  bank_soal_id: string;
  jumlah_soal: number;
  durasi_menit: number;
  jadwal_mulai: string;
  jadwal_selesai: string;
  tampilkan_hasil: boolean;
  status_peserta?: string;
  toleransi_tab_switch: number;
  waktu_mulai?: string;
  waktu_selesai?: string;
}

export interface ExamQuestion {
  id: string;
  tipe: string;
  konten: string;
  bobot_poin: number;
  media_url?: string;
  opsi?: { id: string; konten: string; urutan: number }[];
  jawaban?: string;
}

export interface ExamAttempt {
  event_id: string;
  status: string;
  waktu_mulai?: string;
  batas_waktu: string;
  navigasi_soal: boolean;
  soal: ExamQuestion[];
}

export interface ProctorParticipant {
  id: string;
  siswa?: { user?: User; nis?: string; kelas?: { nama: string } };
  ruang?: { id: string; nama: string };
  ruang_id?: string;
  status: string;
  skor: number;
  total_violations: number;
  online: boolean;
}

export interface RoomSummary {
  ruang_id: string;
  ruang_nama: string;
  total: number;
  active: number;
  done: number;
  blocked: number;
  violations: number;
}

export interface ProctorDashboard {
  event_id: string;
  event_nama: string;
  summary: {
    total: number;
    started: number;
    active: number;
    done: number;
    blocked: number;
    violations: number;
    rooms: RoomSummary[];
  };
  participants: ProctorParticipant[];
  violations: {
    id: string;
    tipe: string;
    waktu: string;
    durasi_detik: number;
    keterangan?: string;
    event_peserta?: ProctorParticipant;
  }[];
}
