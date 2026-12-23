import { Navigate, Outlet } from "react-router-dom";
import { useAuth } from "../hooks/useAuth";
import type { Role } from "../types";

// role が違えば、その人のホームへ戻すガード（staff → /staff、user → /）。RequireAuth の内側で使う
// （読み込み中・role を取れなかったときは RequireAuth が止めるので、ここでは role が必ず入っている）
export default function RequireRole({ role }: { role: Role }) {
  const { role: myRole } = useAuth();
  if (myRole !== role) {
    return <Navigate to={myRole === "staff" ? "/staff" : "/"} replace />;
  }
  return <Outlet />;
}
