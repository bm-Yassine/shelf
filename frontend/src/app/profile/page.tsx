"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { api, ApiError } from "@/lib/api";
import { loginHref, useAuth } from "@/lib/auth";

export default function MyProfilePage() {
  const { me, loading, refresh } = useAuth();
  const router = useRouter();
  const [form, setForm] = useState({ email: "", phone: "", bio: "" });
  const [status, setStatus] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    if (!loading && !me) router.push(loginHref());
    if (me) setForm({ email: me.email, phone: me.phone, bio: me.user.bio });
  }, [loading, me, router]);

  if (loading || !me) return <p className="muted">…</p>;

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setBusy(true);
    setError("");
    setStatus("");
    try {
      await api.updateProfile(form);
      await refresh();
      setStatus("saved");
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "could not save");
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="mx-auto max-w-md">
      <h1 className="serif mb-1 text-3xl font-bold">{me.user.name}</h1>
      <p className="mb-6 muted">
        Your public page is{" "}
        <Link href={`/u/${me.user.name}`} className="underline">
          /u/{me.user.name}
        </Link>
      </p>

      <form onSubmit={submit} className="card space-y-4 p-6">
        <div>
          <label className="label" htmlFor="bio">
            About you <span className="font-normal">(public)</span>
          </label>
          <textarea
            id="bio"
            className="input"
            rows={3}
            placeholder="What do you collect?"
            value={form.bio}
            onChange={(e) => setForm({ ...form, bio: e.target.value })}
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
          🔒 Contact details are only revealed to someone you&apos;ve agreed to trade with.
        </p>

        {error && (
          <p className="text-sm" style={{ color: "var(--plum)" }}>
            {error}
          </p>
        )}
        {status && (
          <p className="text-sm" style={{ color: "var(--green)" }}>
            {status}
          </p>
        )}

        <button type="submit" className="btn w-full" disabled={busy}>
          {busy ? "…" : "Save"}
        </button>
      </form>
    </div>
  );
}
