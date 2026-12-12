import { FormEvent, ReactNode, useEffect, useState } from "react";
import { api, User } from "./api";

function useRoute(): string {
  const [route, setRoute] = useState(window.location.pathname);
  useEffect(() => {
    const onPopState = () => setRoute(window.location.pathname);
    window.addEventListener("popstate", onPopState);
    return () => window.removeEventListener("popstate", onPopState);
  }, []);
  return route;
}

function navigate(path: string) {
  window.history.pushState({}, "", path);
  window.dispatchEvent(new PopStateEvent("popstate"));
}

export function App() {
  const route = useRoute();
  const [user, setUser] = useState<User | null>(null);
  const [restoring, setRestoring] = useState(true);

  useEffect(() => {
    api.me().then(setUser).catch(() => setUser(null)).finally(() => setRestoring(false));
  }, []);

  if (restoring) return <main className="center"><p>Restoring session…</p></main>;
  if (!user) {
    if (route === "/activate") return <ActivationPage />;
    if (route === "/reset") return <ResetPage />;
    return <LoginPage onLogin={setUser} />;
  }
  return <Shell user={user} route={route} onLogout={() => { api.logout().finally(() => setUser(null)); }} />;
}

function LoginPage({ onLogin }: { onLogin: (user: User) => void }) {
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  async function submit(event: FormEvent) {
    event.preventDefault(); setError("");
    try { onLogin(await api.login(username, password)); } catch (err) { setError((err as Error).message); }
  }
  return <AuthCard title="Sign in" onSubmit={submit} error={error}>
    <label>Username<input autoComplete="username" value={username} onChange={(e) => setUsername(e.target.value)} required /></label>
    <label>Password<input type="password" autoComplete="current-password" value={password} onChange={(e) => setPassword(e.target.value)} required /></label>
    <button type="submit">Sign in</button>
    <a href="/reset" onClick={(e) => { e.preventDefault(); navigate("/reset"); }}>Forgot password?</a>
  </AuthCard>;
}

function ActivationPage() {
  const params = new URLSearchParams(window.location.search);
  const [email, setEmail] = useState(""); const [password, setPassword] = useState(""); const [message, setMessage] = useState("");
  async function submit(event: FormEvent) { event.preventDefault(); try { setMessage((await api.activate(params.get("token") ?? "", email, password)).status); } catch (err) { setMessage((err as Error).message); } }
  return <AuthCard title="Activate account" onSubmit={submit} error={message}><label>Email<input type="email" value={email} onChange={(e) => setEmail(e.target.value)} required /></label><label>Choose password<input type="password" value={password} onChange={(e) => setPassword(e.target.value)} minLength={12} required /></label><button type="submit">Activate</button></AuthCard>;
}

function ResetPage() {
  const params = new URLSearchParams(window.location.search); const [identifier, setIdentifier] = useState(""); const [password, setPassword] = useState(""); const [message, setMessage] = useState("");
  async function request(event: FormEvent) { event.preventDefault(); try { setMessage((await api.resetRequest(identifier)).status); } catch (err) { setMessage((err as Error).message); } }
  async function reset(event: FormEvent) { event.preventDefault(); try { setMessage((await api.reset(params.get("token") ?? "", password)).status); } catch (err) { setMessage((err as Error).message); } }
  return <AuthCard title="Password recovery" onSubmit={params.get("token") ? reset : request} error={message}>{params.get("token") ? <label>New password<input type="password" value={password} onChange={(e) => setPassword(e.target.value)} minLength={12} required /></label> : <label>Username or email<input value={identifier} onChange={(e) => setIdentifier(e.target.value)} required /></label>}<button type="submit">Continue</button></AuthCard>;
}

function AuthCard({ title, onSubmit, error, children }: { title: string; onSubmit: (event: FormEvent) => void; error: string; children: ReactNode }) {
  return <main className="center"><form className="card" onSubmit={onSubmit}><p className="eyebrow">VAULTECH</p><h1>{title}</h1>{error && <p className="error" role="alert">{error}</p>}{children}</form></main>;
}

function Shell({ user, route, onLogout }: { user: User; route: string; onLogout: () => void }) {
  return <div className="app"><header><strong>Vaultech</strong><nav><a href="/" onClick={(e) => { e.preventDefault(); navigate("/"); }}>Home</a><a href="/settings" onClick={(e) => { e.preventDefault(); navigate("/settings"); }}>Settings</a>{user.role === "admin" && <a href="/admin" onClick={(e) => { e.preventDefault(); navigate("/admin"); }}>Administration</a>}</nav><button className="secondary" onClick={onLogout}>Log out</button></header><main className="content">{route === "/settings" ? <Settings /> : route === "/admin" && user.role === "admin" ? <AdminShell /> : <section><p className="eyebrow">Authenticated shell</p><h1>Welcome, {user.username}</h1><p>Your authenticated session is active. Protected routes still enforce authorization on the API.</p>{user.student_profile && <div className="card"><h2>Student profile</h2><p>{user.student_profile.full_name}</p><p>Student code: {user.student_profile.student_code}</p><p>University: {user.student_profile.university_id} · Department: {user.student_profile.department_id}</p></div>}{user.professor_profile && <div className="card"><h2>Professor profile</h2><p>{user.professor_profile.full_name}</p><p>{user.professor_profile.academic_rank ?? "Academic profile"}</p></div>}</section>}</main></div>;
}

function Settings() {
  const [email, setEmail] = useState(""); const [current, setCurrent] = useState(""); const [next, setNext] = useState(""); const [message, setMessage] = useState("");
  async function saveEmail(e: FormEvent) { e.preventDefault(); try { setMessage((await api.changeEmail(email)).status); } catch (err) { setMessage((err as Error).message); } }
  async function savePassword(e: FormEvent) { e.preventDefault(); try { setMessage((await api.changePassword(current, next)).status); } catch (err) { setMessage((err as Error).message); } }
  return <section className="grid"><form className="card" onSubmit={saveEmail}><h2>Recovery email</h2><label>New email<input type="email" value={email} onChange={(e) => setEmail(e.target.value)} required /></label><button type="submit">Verify new email</button></form><form className="card" onSubmit={savePassword}><h2>Password</h2><label>Current password<input type="password" value={current} onChange={(e) => setCurrent(e.target.value)} required /></label><label>New password<input type="password" minLength={12} value={next} onChange={(e) => setNext(e.target.value)} required /></label><button type="submit">Change password</button></form>{message && <p role="status">{message}</p>}</section>;
}

function AdminShell() {
  const [accounts, setAccounts] = useState<User[]>([]); const [message, setMessage] = useState("");
  const [username, setUsername] = useState(""); const [email, setEmail] = useState(""); const [role, setRole] = useState<"student" | "professor">("student"); const [fullName, setFullName] = useState("");
  useEffect(() => { api.listAccounts().then((result) => setAccounts(result.data)).catch((err) => setMessage((err as Error).message)); }, []);
  async function create(event: FormEvent) { event.preventDefault(); try { const created = await api.createAccount({ username, email, role, full_name: fullName }); setAccounts((current) => [created, ...current]); setMessage("Invitation queued"); } catch (err) { setMessage((err as Error).message); } }
  async function changeStatus(account: User, status: string) { try { await api.updateStatus(account.id, status, "admin action"); setAccounts((current) => current.map((item) => item.id === account.id ? { ...item, status } : item)); } catch (err) { setMessage((err as Error).message); } }
  return <section className="grid"><form className="card" onSubmit={create}><p className="eyebrow">Administration</p><h1>Create account</h1><label>Username<input value={username} onChange={(e) => setUsername(e.target.value)} required /></label><label>Email<input type="email" value={email} onChange={(e) => setEmail(e.target.value)} required /></label><label>Full name<input value={fullName} onChange={(e) => setFullName(e.target.value)} required /></label><label>Role<select value={role} onChange={(e) => setRole(e.target.value as "student" | "professor")}><option value="student">Student</option><option value="professor">Professor</option></select></label><button type="submit">Create pending account</button>{message && <p role="status">{message}</p>}</form><div className="card"><h2>Accounts</h2>{accounts.map((account) => <div className="account" key={account.id}><strong>{account.username}</strong><span>{account.role} · {account.status}</span>{account.status === "active" && <button className="secondary" onClick={() => changeStatus(account, "suspended")}>Suspend</button>}{account.status === "suspended" && <button className="secondary" onClick={() => changeStatus(account, "active")}>Reactivate</button>}</div>)}</div></section>;
}
