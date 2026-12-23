// Go の認証まわりの API でやり取りする形（docs/api.md）。JSON のキーは snake_case のまま

export type Role = "user" | "staff";

// GET /me のレスポンス。store_id は、スタッフでなければ null
export type Me = {
  user_id: string;
  role: Role;
  store_id: number | null;
};

// POST /staff/claim のレスポンス
export type ClaimStaffResponse = {
  role: "staff";
  store_id: number;
};
