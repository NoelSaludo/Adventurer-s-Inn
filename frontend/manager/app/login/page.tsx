"use client";

import { FormEvent, Suspense, useEffect, useState } from "react";
import { useRouter, useSearchParams } from "next/navigation";
import { createClient } from "@/lib/supabase/client";
import { INVALID_MANAGER_CREDENTIALS, isManagerUuid, managerEmailFromUuid } from "@/lib/manager-auth";

function ManagerLoginForm() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const [managerId, setManagerId] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    const supabase = createClient();
    void supabase.auth.getUser().then(({ data }) => { if (data.user) router.replace("/dashboard"); });
  }, [router]);

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError("");
    const normalizedId = managerId.trim();
    if (!isManagerUuid(normalizedId)) { setError("Enter a valid manager UUID."); return; }
    if (!password) { setError("Enter your password."); return; }
    setLoading(true);
    const supabase = createClient();
    const { data, error: authError } = await supabase.auth.signInWithPassword({ email: managerEmailFromUuid(normalizedId), password });
    if (authError) {
      setError(INVALID_MANAGER_CREDENTIALS);
      setLoading(false);
      return;
    }

    const authenticatedManagerId = data.user?.app_metadata?.manager_id;
    if (typeof authenticatedManagerId !== "string" || authenticatedManagerId.toLowerCase() !== normalizedId.toLowerCase()) {
      await supabase.auth.signOut();
      setError("This account is not configured for manager access. Contact an administrator.");
      setLoading(false);
      return;
    }
    router.replace(searchParams.get("next") || "/dashboard");
    router.refresh();
  }

  return <main className="auth-shell"><section className="auth-card"><div className="logo-mark">AI</div><p className="eyebrow">ADVENTURER&apos;S INN · MANAGER PORTAL</p><h1>Welcome back.</h1><p className="intro">Sign in to manage your properties, rooms, and reservations.</p><form onSubmit={submit} noValidate><label>Manager ID<input value={managerId} onChange={(e) => setManagerId(e.target.value)} placeholder="xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx" autoComplete="username" /></label><label>Password<input type="password" value={password} onChange={(e) => setPassword(e.target.value)} placeholder="Enter your password" autoComplete="current-password" /></label>{error && <p className="form-error" role="alert">{error}</p>}<button className="submit-button" disabled={loading}>{loading ? "Signing in…" : "Sign in"}</button></form><p className="secure-note">Your credentials are verified securely by Supabase Authentication.</p></section></main>;
}

export default function ManagerLoginPage() {
  return <Suspense fallback={<main className="auth-shell"><section className="auth-card"><p className="intro">Loading manager sign-in…</p></section></main>}><ManagerLoginForm /></Suspense>;
}
