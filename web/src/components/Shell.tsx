import { useState } from "react";
import {
  BookOpenCheck,
  ChevronDown,
  ClipboardList,
  GraduationCap,
  LayoutDashboard,
  LogOut,
  Menu,
  PanelLeftClose,
  ShieldCheck,
  Users,
  X,
} from "lucide-react";
import { Link, NavLink, Outlet, useNavigate } from "react-router-dom";
import { roleLabel, useAuth } from "../auth";

export default function Shell() {
  const { user, signOut } = useAuth();
  const [mobileOpen, setMobileOpen] = useState(false);
  const navigate = useNavigate();

  if (!user) return null;
  const student = user.role === "siswa";
  const items = student
    ? [{ label: "Ujian saya", to: "/", icon: BookOpenCheck }]
    : [
        { label: "Ringkasan", to: "/", icon: LayoutDashboard },
        { label: "Event ujian", to: "/events", icon: ClipboardList },
        { label: "Data master", to: "/data", icon: Users },
      ];

  const leave = () => {
    signOut();
    navigate("/login", { replace: true });
  };
  const navigation = (
    <>
      <div className="flex items-center gap-3 px-5 pb-8 pt-7">
        <div className="grid h-10 w-10 place-items-center rounded-xl bg-teal-500 text-white">
          <GraduationCap size={23} strokeWidth={2.2} />
        </div>
        <div>
          <p className="font-extrabold tracking-tight text-ink">TesOnline</p>
          <p className="text-xs font-medium text-muted">Ruang belajar digital</p>
        </div>
      </div>
      <p className="px-5 pb-2 text-[10px] font-bold uppercase tracking-[0.18em] text-slate-400">
        Menu utama
      </p>
      <nav className="space-y-1 px-3" aria-label="Navigasi utama">
        {items.map(({ label, to, icon: Icon }) => (
          <NavLink
            key={to}
            to={to}
            end={to === "/"}
            onClick={() => setMobileOpen(false)}
            className={({ isActive }) =>
              `flex min-h-11 items-center gap-3 rounded-xl px-3 text-sm font-semibold transition-colors duration-200 ${
                isActive
                  ? "bg-teal-50 text-teal-700"
                  : "text-slate-600 hover:bg-slate-50 hover:text-ink"
              }`
            }
          >
            <Icon size={18} />
            {label}
          </NavLink>
        ))}
      </nav>
      <div className="mt-auto border-t border-line p-4">
        <div className="mb-3 flex items-center gap-3 px-1">
          <div className="grid h-10 w-10 shrink-0 place-items-center rounded-full bg-teal-100 text-sm font-bold text-teal-700">
            {user.nama_lengkap.slice(0, 1).toUpperCase()}
          </div>
          <div className="min-w-0 flex-1">
            <p className="truncate text-sm font-bold text-ink">{user.nama_lengkap}</p>
            <p className="text-xs text-muted">{roleLabel(user.role)}</p>
          </div>
          <ChevronDown size={16} className="text-slate-400" aria-hidden="true" />
        </div>
        <button
          type="button"
          onClick={leave}
          className="flex min-h-11 w-full items-center gap-3 rounded-xl px-3 text-sm font-semibold text-slate-600 transition-colors hover:bg-red-50 hover:text-red-700"
        >
          <LogOut size={18} />
          Keluar
        </button>
      </div>
    </>
  );

  return (
    <div className="min-h-screen bg-canvas">
      <aside className="fixed inset-y-0 left-0 z-30 hidden w-64 flex-col border-r border-line bg-white lg:flex">
        {navigation}
      </aside>
      {mobileOpen && (
        <div className="fixed inset-0 z-40 lg:hidden">
          <button
            type="button"
            className="absolute inset-0 cursor-pointer bg-ink/40"
            aria-label="Tutup menu"
            onClick={() => setMobileOpen(false)}
          />
          <aside className="relative flex h-full w-[min(18rem,88vw)] flex-col bg-white shadow-xl">
            <button
              type="button"
              onClick={() => setMobileOpen(false)}
              className="absolute right-3 top-4 grid h-10 w-10 cursor-pointer place-items-center rounded-lg text-slate-500 hover:bg-slate-100"
              aria-label="Tutup navigasi"
            >
              <X size={20} />
            </button>
            {navigation}
          </aside>
        </div>
      )}
      <div className="min-h-screen lg:pl-64">
        <header className="sticky top-0 z-20 flex h-[68px] items-center justify-between border-b border-line bg-white/95 px-4 backdrop-blur sm:px-7">
          <button
            type="button"
            onClick={() => setMobileOpen(true)}
            className="grid h-10 w-10 cursor-pointer place-items-center rounded-lg text-slate-600 hover:bg-slate-100 lg:hidden"
            aria-label="Buka navigasi"
          >
            <Menu size={21} />
          </button>
          <div className="hidden items-center gap-2 text-xs font-medium text-muted sm:flex">
            <ShieldCheck size={16} className="text-teal-600" />
            Lingkungan ujian yang aman dan terpantau
          </div>
          <Link to="/" className="ml-auto flex items-center gap-2 text-sm font-bold text-teal-700 lg:hidden">
            <GraduationCap size={20} />
            TesOnline
          </Link>
          <div className="hidden items-center gap-2 rounded-full bg-canvas px-3 py-2 text-xs font-semibold text-slate-600 lg:flex">
            <PanelLeftClose size={15} className="text-teal-600" />
            {roleLabel(user.role)}
          </div>
        </header>
        <main className="mx-auto w-full max-w-[1440px] px-4 py-6 sm:px-7 sm:py-8">
          <Outlet />
        </main>
      </div>
    </div>
  );
}
