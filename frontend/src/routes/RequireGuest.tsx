import { Navigate, Outlet } from "react-router-dom";
import LoadingSpinner from "../components/LoadingSpinner";
import { useAuth } from "../hooks/useAuth";

// ログイン済みの人に /entry・/login を見せないガード。/ へ送れば、staff は RequireRole が /staff へ送る
export default function RequireGuest() {
  const { session, loading } = useAuth();
  if (session) return <Navigate to="/" replace />;
  if (loading) return <LoadingSpinner />;
  return <Outlet />;
}
