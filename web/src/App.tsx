import { Navigate, Route, Routes, useLocation } from "react-router-dom";
import { useAuth } from "./auth";
import Shell from "./components/Shell";
import DashboardPage from "./pages/DashboardPage";
import DataPage from "./pages/DataPage";
import ExamPage from "./pages/ExamPage";
import LoginPage from "./pages/LoginPage";
import ProctorPage from "./pages/ProctorPage";
import ResultPage from "./pages/ResultPage";

function ProtectedShell() {
  const { user, loading } = useAuth();
  const location = useLocation();
  if (loading) return <div className="grid min-h-screen place-items-center text-sm font-semibold text-muted">Memeriksa sesi...</div>;
  if (!user) return <Navigate to="/login" replace state={{ from: location.pathname }} />;
  return <Shell />;
}

function ProtectedExam() {
  const { user, loading } = useAuth();
  if (loading) return <div className="grid min-h-screen place-items-center text-sm font-semibold text-muted">Memeriksa sesi...</div>;
  if (!user) return <Navigate to="/login" replace />;
  if (user.role !== "siswa") return <Navigate to="/" replace />;
  return <ExamPage />;
}

function RoleRoute({ roles, children }: { roles: string[]; children: React.ReactNode }) {
  const { user } = useAuth();
  if (!user || !roles.includes(user.role)) return <Navigate to="/" replace />;
  return children;
}

export default function App() {
  const { user } = useAuth();
  return (
    <Routes>
      <Route path="/login" element={<LoginPage />} />
      <Route path="/exam/:eventID" element={<ProtectedExam />} />
      <Route element={<ProtectedShell />}>
        <Route index element={<DashboardPage />} />
        <Route path="/events" element={<RoleRoute roles={["admin", "guru"]}><DashboardPage /></RoleRoute>} />
        <Route path="/data" element={<RoleRoute roles={["admin", "guru"]}><DataPage /></RoleRoute>} />
        <Route path="/result/:eventID" element={<RoleRoute roles={["siswa"]}><ResultPage /></RoleRoute>} />
        <Route path="/ujian/:eventID/pengawas" element={<RoleRoute roles={["admin", "guru"]}><ProctorPage /></RoleRoute>} />
      </Route>
      <Route path="*" element={<Navigate to={user ? "/" : "/login"} replace />} />
    </Routes>
  );
}
