import { useState, type FormEvent } from "react";
import { ArrowRight, BookOpenCheck, CircleHelp, Eye, EyeOff, ShieldCheck } from "lucide-react";
import { Navigate, useLocation, useNavigate } from "react-router-dom";
import { ApiError } from "../api";
import { useAuth } from "../auth";

export default function LoginPage() {
  const { user, signIn, loading } = useAuth();
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [showPassword, setShowPassword] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState("");
  const navigate = useNavigate();
  const location = useLocation();

  if (loading) return <div className="grid min-h-screen place-items-center text-muted">Memeriksa sesi...</div>;
  if (user) return <Navigate to="/" replace />;

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError("");
    setSubmitting(true);
    try {
      await signIn(username.trim(), password);
      const destination = (location.state as { from?: string } | null)?.from ?? "/";
      navigate(destination, { replace: true });
    } catch (reason) {
      setError(reason instanceof ApiError ? reason.message : "Login gagal. Periksa kembali data Anda.");
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <main className="min-h-screen bg-canvas lg:grid lg:grid-cols-[1.05fr_0.95fr]">
      <section className="relative hidden min-h-screen overflow-hidden bg-teal-900 px-12 py-10 text-white lg:flex lg:flex-col lg:justify-between xl:px-20">
        <div className="absolute -right-36 -top-32 h-[28rem] w-[28rem] rounded-full border border-white/10" />
        <div className="absolute -right-16 -top-12 h-[22rem] w-[22rem] rounded-full border border-white/10" />
        <div className="relative flex items-center gap-3">
          <div className="grid h-11 w-11 place-items-center rounded-xl bg-white text-teal-700">
            <BookOpenCheck size={23} />
          </div>
          <span className="text-lg font-extrabold">TesOnline</span>
        </div>
        <div className="relative max-w-xl">
          <span className="mb-5 inline-flex items-center gap-2 rounded-full border border-white/20 px-3 py-1.5 text-xs font-semibold text-teal-100">
            <ShieldCheck size={14} /> Belajar dan ujian, lebih terarah
          </span>
          <h1 className="text-5xl font-extrabold leading-[1.15] tracking-tight xl:text-6xl">
            Fokus pada proses. Tumbuh bersama.
          </h1>
          <p className="mt-6 max-w-lg text-base leading-7 text-teal-100">
            Satu ruang untuk mengelola ujian, mendampingi siswa, dan melihat perkembangan belajar dengan lebih jelas.
          </p>
          <div className="mt-10 flex items-center gap-4 border-t border-white/15 pt-6">
            <div className="flex -space-x-2">
              {["A", "B", "C"].map((letter) => (
                <span key={letter} className="grid h-9 w-9 place-items-center rounded-full border-2 border-teal-900 bg-teal-100 text-xs font-bold text-teal-800">
                  {letter}
                </span>
              ))}
            </div>
            <p className="text-sm text-teal-100">Platform terpadu untuk seluruh komunitas sekolah</p>
          </div>
        </div>
        <p className="relative text-xs text-teal-200/80">TesOnline · Portal pembelajaran sekolah</p>
      </section>

      <section className="flex min-h-screen flex-col justify-center px-5 py-10 sm:px-10 lg:px-14 xl:px-24">
        <div className="mx-auto w-full max-w-[430px]">
          <div className="mb-10 flex items-center gap-3 lg:hidden">
            <div className="grid h-10 w-10 place-items-center rounded-xl bg-teal-500 text-white">
              <BookOpenCheck size={22} />
            </div>
            <span className="text-lg font-extrabold text-ink">TesOnline</span>
          </div>
          <div className="mb-8">
            <p className="mb-2 text-sm font-bold uppercase tracking-[0.14em] text-teal-700">Selamat datang</p>
            <h2 className="text-3xl font-extrabold tracking-tight text-ink">Masuk ke akun Anda</h2>
            <p className="mt-2 text-sm leading-6 text-muted">Gunakan akun sekolah untuk melanjutkan ke ruang belajar.</p>
          </div>
          <form onSubmit={submit} className="space-y-5">
            <label className="block text-sm font-semibold text-ink">
              Nama pengguna
              <input
                autoComplete="username"
                required
                value={username}
                onChange={(event) => setUsername(event.target.value)}
                className="mt-2 h-12 w-full rounded-xl border border-line bg-white px-4 text-sm font-medium placeholder:text-slate-400"
                placeholder="Masukkan nama pengguna"
              />
            </label>
            <label className="block text-sm font-semibold text-ink">
              Kata sandi
              <span className="relative mt-2 block">
                <input
                  autoComplete="current-password"
                  required
                  type={showPassword ? "text" : "password"}
                  value={password}
                  onChange={(event) => setPassword(event.target.value)}
                  className="h-12 w-full rounded-xl border border-line bg-white px-4 pr-12 text-sm font-medium placeholder:text-slate-400"
                  placeholder="Masukkan kata sandi"
                />
                <button
                  type="button"
                  onClick={() => setShowPassword((value) => !value)}
                  className="absolute inset-y-0 right-1 grid w-10 cursor-pointer place-items-center rounded-lg text-slate-500 hover:bg-slate-50"
                  aria-label={showPassword ? "Sembunyikan kata sandi" : "Tampilkan kata sandi"}
                >
                  {showPassword ? <EyeOff size={18} /> : <Eye size={18} />}
                </button>
              </span>
            </label>
            {error && (
              <div role="alert" className="rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-sm font-medium text-red-800">
                {error}
              </div>
            )}
            <button
              type="submit"
              disabled={submitting}
              className="flex h-12 w-full cursor-pointer items-center justify-center gap-2 rounded-xl bg-teal-600 px-4 text-sm font-bold text-white transition-colors duration-200 hover:bg-teal-700 disabled:cursor-not-allowed disabled:opacity-60"
            >
              {submitting ? "Memverifikasi..." : "Masuk ke portal"}
              {!submitting && <ArrowRight size={17} />}
            </button>
          </form>
          <div className="mt-8 flex items-start gap-3 rounded-xl border border-line bg-white p-4">
            <CircleHelp size={18} className="mt-0.5 shrink-0 text-teal-700" />
            <p className="text-xs leading-5 text-muted">
              Tidak bisa masuk? Hubungi administrator sekolah untuk bantuan akses akun.
            </p>
          </div>
          <p className="mt-10 text-center text-xs text-slate-500">Akses Anda dilindungi dan hanya tersedia untuk pengguna sekolah.</p>
        </div>
      </section>
    </main>
  );
}
