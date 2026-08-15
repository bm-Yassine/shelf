"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { api, ApiError } from "@/lib/api";
import { nextAfterLogin, useAuth } from "@/lib/auth";

export default function RegisterPage() {
  const router = useRouter();
  const { refresh } = useAuth();
  const [form, setForm] = useState({ name: "", password: "", email: "", phone: "" });
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const [nextQuery, setNextQuery] = useState("");
  useEffect(() => setNextQuery(window.location.search), []);

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setBusy(true);
    setError("");
    try {
      await api.register(form);
      await refresh();
      router.push(nextAfterLogin());
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "could not sign you up");
      setBusy(false);
    }
  }

  return (
    <div className="mx-auto max-w-md">
      <h1 className="serif mb-1 text-3xl font-bold">Join the shelf</h1>
      <p className="mb-6 muted">List what you have, find what you want.</p>

      <form onSubmit={submit} className="card space-y-4 p-6">
        <div>
          <label className="label" htmlFor="name">
            Username
          </label>
          <input
            id="name"
            className="input"
            minLength={3}
            maxLength={30}
            value={form.name}
            onChange={(e) => setForm({ ...form, name: e.target.value })}
            required
            autoFocus
          />
        </div>

        <div>
          <label className="label" htmlFor="password">
            Password <span className="font-normal">(at least 8 characters)</span>
          </label>
          <input
            id="password"
            type="password"
            className="input"
            minLength={8}
            value={form.password}
            onChange={(e) => setForm({ ...form, password: e.target.value })}
            required
          />
        </div>

        <div>
          <label className="label" htmlFor="email">
            Email
          </label>
          <input
            id="email"
            type="email"
            className="input"
            value={form.email}
            onChange={(e) => setForm({ ...form, email: e.target.value })}
            required
          />
        </div>

        <div>
          <label className="label" htmlFor="phone">
            Phone <span className="font-normal">(optional)</span>
          </label>
          <input
            id="phone"
            className="input"
            value={form.phone}
            onChange={(e) => setForm({ ...form, phone: e.target.value })}
          />
        </div>

        <p className="rounded-lg p-3 text-xs muted" style={{ backgroundColor: "var(--green-soft)" }}>
          🔒 Your email and phone stay hidden. They&apos;re only shared with the other collector
          once you both agree to a trade.
        </p>

        {error && (
          <p className="text-sm" style={{ color: "var(--plum)" }}>
            {error}
          </p>
        )}

        <button type="submit" className="btn w-full" disabled={busy}>
          {busy ? "…" : "Create account"}
        </button>

        <p className="text-center text-sm muted">
          Already have one?{" "}
          <Link href={`/login${nextQuery}`} className="underline">
            Log in
          </Link>
        </p>
      </form>
    </div>
  );
}
