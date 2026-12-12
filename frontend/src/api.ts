export type User = {
  id: number;
  username: string;
  email: string;
  role: "student" | "professor" | "admin";
  status: string;
  student_profile?: { full_name: string; student_code: string; university_id: number; department_id: number; degree_level_id: number; major_id: number; cohort_id: number };
  professor_profile?: { full_name: string; university_id: number; department_id: number; academic_rank?: string; bio?: string };
};

type APIError = { error?: { message?: string } };

function csrfToken(): string | undefined {
  return document.cookie
    .split(";")
    .map((part) => part.trim())
    .find((part) => part.startsWith("vaultech_csrf="))
    ?.split("=")[1];
}

async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
  const headers = new Headers(init.headers);
  if (init.body) headers.set("Content-Type", "application/json");
  const method = (init.method ?? "GET").toUpperCase();
  const csrf = csrfToken();
  if (csrf && !["GET", "HEAD", "OPTIONS"].includes(method)) headers.set("X-CSRF-Token", csrf);

  const response = await fetch(path, { ...init, headers, credentials: "same-origin" });
  if (!response.ok) {
    const body = (await response.json().catch(() => ({}))) as APIError;
    throw new Error(body.error?.message ?? "Request failed");
  }
  return (await response.json()) as T;
}

export const api = {
  me: () => request<User>("/api/v1/auth/me"),
  login: (username: string, password: string) =>
    request<User>("/api/v1/auth/login", { method: "POST", body: JSON.stringify({ username, password }) }),
  logout: () => request<{ status: string }>("/api/v1/auth/logout", { method: "POST", body: "{}" }),
  activate: (token: string, email: string, password: string) =>
    request<{ status: string }>("/api/v1/auth/activate", { method: "POST", body: JSON.stringify({ token, email, password }) }),
  resetRequest: (identifier: string) =>
    request<{ status: string }>("/api/v1/auth/reset-request", { method: "POST", body: JSON.stringify({ identifier }) }),
  reset: (token: string, password: string) =>
    request<{ status: string }>("/api/v1/auth/reset", { method: "POST", body: JSON.stringify({ token, password }) }),
  changePassword: (currentPassword: string, newPassword: string) =>
    request<{ status: string }>("/api/v1/auth/password", { method: "POST", body: JSON.stringify({ current_password: currentPassword, new_password: newPassword }) }),
  changeEmail: (email: string) =>
    request<{ status: string }>("/api/v1/auth/email", { method: "POST", body: JSON.stringify({ email }) }),
  createAccount: (account: Record<string, unknown>) =>
    request<User>("/api/v1/admin/accounts", { method: "POST", body: JSON.stringify(account) }),
  listAccounts: () => request<{ data: User[] }>("/api/v1/admin/accounts"),
  updateStatus: (user_id: number, status: string, reason: string) =>
    request<{ status: string }>("/api/v1/admin/accounts/status", { method: "PATCH", body: JSON.stringify({ user_id, status, reason }) }),
};
