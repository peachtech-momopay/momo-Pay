// Go の API への通信の共通処理（docs/frontend.md の services/）。
// 画面やフックからは fetch を直接呼ばず、各 service からこの apiFetch を使う。
// トークン（Authorization）を付けるのは FE-4b で足す

// 接続先（/api/v1 まで）。frontend/.env の VITE_API_BASE_URL。未設定ならローカルの Go
const API_BASE_URL = (
  import.meta.env.VITE_API_BASE_URL ?? "http://localhost:8080/api/v1"
).replace(/\/+$/, "");

// これより長くかかったら打ち切り、ApiError（status 0）にする
const TIMEOUT_MS = 10_000;

// Go の API の呼び出しが失敗したときに投げるエラー。
// status は HTTP のステータス（404 など）。サーバーに届かなかった・時間切れのときは 0。
// body は Go が返した JSON（{"error":"out of stock","product_id":1} など）。無ければ null
export class ApiError extends Error {
  readonly status: number;
  readonly body: unknown;

  constructor(status: number, message: string, body: unknown = null) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.body = body;
  }
}

// path は /api/v1 より後ろ（"/products/scan?…" など）。
// 成功したらレスポンスの JSON を T として返し、失敗したら ApiError を投げる
export async function apiFetch<T>(
  path: string,
  init: RequestInit = {},
): Promise<T> {
  const headers = new Headers(init.headers);
  // JSON.stringify した本文を送るときだけ Content-Type を付ける
  if (typeof init.body === "string" && !headers.has("Content-Type")) {
    headers.set("Content-Type", "application/json");
  }

  let res: Response;
  try {
    res = await fetch(`${API_BASE_URL}${path}`, {
      ...init,
      headers,
      signal: init.signal ?? AbortSignal.timeout(TIMEOUT_MS),
    });
  } catch (err) {
    // サーバーに届かなかった（オフライン・CORS で止められた・時間切れなど）
    throw new ApiError(0, err instanceof Error ? err.message : "network error");
  }

  // 本文が空・JSON でないこともあるので、読めなければ null にする
  const body: unknown = await res.json().catch(() => null);

  if (!res.ok) {
    const message =
      errorMessage(body) ?? (res.statusText || `HTTP ${res.status}`);
    throw new ApiError(res.status, message, body);
  }
  return body as T;
}

// Go のエラーの形 {"error":"…"}（docs/api.md）から文言を取り出す
function errorMessage(body: unknown): string | undefined {
  if (
    typeof body === "object" &&
    body !== null &&
    "error" in body &&
    typeof body.error === "string"
  ) {
    return body.error;
  }
  return undefined;
}
