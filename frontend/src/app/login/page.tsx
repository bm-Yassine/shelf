"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { api, ApiError } from "@/lib/api";
import { nextAfterLogin, useAuth } from "@/lib/auth";

export default function LoginPage() {
  const router = useRouter();
  const { refresh } = useAuth();
  const [form, setForm] = useState({ name: "", password: "" });
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  // carry ?next= over to the register page, so either route comes back here
  const [nextQuery, setNextQuery] = useState("");
  useEffect(() => setNextQuery(window.location.search), []);

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setBusy(true);
    setError("");
    try {
      await api.login(form.name, form.password);
      await refresh();
      router.push(nextAfterLogin()); // back where they were, if they came from an action
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "could not log in");
      setBusy(false);
    }
  }

  return (
    <div className="mx-auto max-w-md">
      <h1 className="serif mb-1 text-3xl font-bold">Welcome back</h1>
      <p className="mb-6 muted">Your shelf is where you left it.</p>

      <form onSubmit={submit} className="card space-y-4 p-6">
        <div>
          <label className="label" htmlFor="name">
            Username
          </label>
          <input
            id="name"
            className="input"
            value={form.name}
            onChange={(e) => setForm({ ...form, name: e.target.value })}
            required
            autoFocus
          />
        </div>

        <div>
          <label className="label" htmlFor="password">
            Password
          </label>
          <input
            id="password"
            type="password"
            className="input"
            value={form.password}
            onChange={(e) => setForm({ ...form, password: e.target.value })}
            required
          />
        </div>

        {error && (
          <p className="text-sm" style={{ color: "var(--plum)" }}>
            {error}
          </p>
        )}

        <button type="submit" className="btn w-full" disabled={busy}>
          {busy ? "…" : "Log in"}
        </button>

        <p className="text-center text-sm muted">
          New here?{" "}
          <Link href={`/register${nextQuery}`} className="underline">
            Create an account
          </Link>
        </p>
      </form>
    </div>
  );
}
