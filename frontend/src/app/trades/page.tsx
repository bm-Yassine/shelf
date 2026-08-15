"use client";

import Link from "next/link";
import { useCallback, useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { api, ApiError, type Trade } from "@/lib/api";
import { loginHref, useAuth } from "@/lib/auth";

const statusStyle: Record<Trade["status"], { label: string; color: string }> = {
  pending: { label: "waiting", color: "var(--brass)" },
  accepted: { label: "accepted", color: "var(--green)" },
  declined: { label: "declined", color: "var(--muted)" },
  cancelled: { label: "cancelled", color: "var(--muted)" },
};

function TradeCard({ trade, meId, onAction }: { trade: Trade; meId: number; onAction: () => void }) {
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  const incoming = trade.receiverId === meId;
  const other = incoming ? trade.proposerName : trade.receiverName;
  // what each side gives, from my point of view
  const iGive = incoming ? trade.wantedItem : trade.offeredItem;
  const iGet = incoming ? trade.offeredItem : trade.wantedItem;

  async function act(action: "accept" | "decline" | "cancel") {
    setBusy(true);
    setError("");
    try {
      await api.respondToTrade(trade.id, action);
      onAction();
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "could not update");
    } finally {
      setBusy(false);
    }
  }

  return (
    <article className="card p-5">
      <div className="mb-3 flex flex-wrap items-center justify-between gap-2">
        <span className="text-sm muted">
          {incoming ? (
            <>
              <b style={{ color: "var(--ink)" }}>{other}</b> wants to trade with you
            </>
          ) : (
            <>
              you offered <b style={{ color: "var(--ink)" }}>{other}</b>
            </>
          )}
        </span>
        <span
          className="rounded-full px-2.5 py-0.5 text-xs font-medium"
          style={{ backgroundColor: "var(--green-soft)", color: statusStyle[trade.status].color }}
        >
          {statusStyle[trade.status].label}
        </span>
      </div>

      <div className="grid items-center gap-3 sm:grid-cols-[1fr_auto_1fr]">
        <Link href={`/items/${iGive.id}`} className="rounded-lg p-3" style={{ backgroundColor: "var(--paper)" }}>
          <div className="text-xs muted">you give</div>
          <div className="serif font-semibold">{iGive.title}</div>
          <div className="text-xs muted">
            {iGive.category.emoji} {iGive.category.name}
          </div>
        </Link>

        <div className="text-center text-xl muted">⇄</div>

        <Link href={`/items/${iGet.id}`} className="rounded-lg p-3" style={{ backgroundColor: "var(--paper)" }}>
          <div className="text-xs muted">you get</div>
          <div className="serif font-semibold">{iGet.title}</div>
          <div className="text-xs muted">
            {iGet.category.emoji} {iGet.category.name}
          </div>
        </Link>
      </div>

      {trade.message && (
        <p className="mt-3 rounded-lg p-3 text-sm italic" style={{ backgroundColor: "var(--paper)" }}>
          “{trade.message}”
        </p>
      )}

      {/* the whole point of the app: contacts appear once both agreed */}
      {trade.status === "accepted" && trade.contact && (
        <div
          className="mt-4 rounded-lg p-4"
          style={{ backgroundColor: "var(--green-soft)", border: "1px solid var(--line)" }}
        >
          <div className="serif font-semibold" style={{ color: "var(--green)" }}>
            ✉ Say hello to {trade.contact.name}
          </div>
          <p className="mt-1 text-sm muted">
            Arrange the handover between yourselves — Shelf stays out of it.
          </p>
          <div className="mt-2 space-y-1 text-sm">
            <div>
              <span className="muted">email: </span>
              <a href={`mailto:${trade.contact.email}`} className="underline">
                {trade.contact.email}
              </a>
            </div>
            {trade.contact.phone && (
              <div>
                <span className="muted">phone: </span>
                <a href={`tel:${trade.contact.phone}`} className="underline">
                  {trade.contact.phone}
                </a>
              </div>
            )}
          </div>
        </div>
      )}

      {error && (
        <p className="mt-2 text-sm" style={{ color: "var(--plum)" }}>
          {error}
        </p>
      )}

      {trade.status === "pending" && (
        <div className="mt-4 flex gap-2">
          {incoming ? (
            <>
              <button onClick={() => act("accept")} className="btn" disabled={busy}>
                Accept & share contacts
              </button>
              <button onClick={() => act("decline")} className="btn-ghost" disabled={busy}>
                Decline
              </button>
            </>
          ) : (
            <button onClick={() => act("cancel")} className="btn-ghost" disabled={busy}>
              Withdraw offer
            </button>
          )}
        </div>
      )}
    </article>
  );
}

export default function TradesPage() {
  const { me, loading: authLoading } = useAuth();
  const router = useRouter();
  const [trades, setTrades] = useState<Trade[]>([]);
  const [loading, setLoading] = useState(true);

  const load = useCallback(async () => {
    try {
      setTrades(await api.trades());
    } catch {
      setTrades([]);
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    if (!authLoading && !me) router.push(loginHref());
    if (me) void load();
  }, [authLoading, me, router, load]);

  if (authLoading || !me) return <p className="muted">…</p>;

  const incoming = trades.filter((t) => t.receiverId === me.user.id && t.status === "pending");
  const outgoing = trades.filter((t) => t.proposerId === me.user.id && t.status === "pending");
  const settled = trades.filter((t) => t.status !== "pending");

  return (
    <div className="space-y-8">
      <div>
        <h1 className="serif text-3xl font-bold">Trades</h1>
        <p className="mt-1 muted">
          Accept an offer and you&apos;ll both get each other&apos;s contact details.
        </p>
      </div>

      {loading ? (
        <p className="muted">loading…</p>
      ) : trades.length === 0 ? (
        <div className="card p-8 text-center">
          <p className="serif text-lg">No trades yet.</p>
          <p className="mt-1 text-sm muted">Find something you like and offer a swap.</p>
          <Link href="/" className="btn mt-4">
            Browse the shelves
          </Link>
        </div>
      ) : (
        <>
          {incoming.length > 0 && (
            <section className="space-y-4">
              <h2 className="serif text-xl font-semibold">Waiting for you ({incoming.length})</h2>
              {incoming.map((trade) => (
                <TradeCard key={trade.id} trade={trade} meId={me.user.id} onAction={load} />
              ))}
            </section>
          )}

          {outgoing.length > 0 && (
            <section className="space-y-4">
              <h2 className="serif text-xl font-semibold">Your offers ({outgoing.length})</h2>
              {outgoing.map((trade) => (
                <TradeCard key={trade.id} trade={trade} meId={me.user.id} onAction={load} />
              ))}
            </section>
          )}

          {settled.length > 0 && (
            <section className="space-y-4">
              <h2 className="serif text-xl font-semibold">History</h2>
              {settled.map((trade) => (
                <TradeCard key={trade.id} trade={trade} meId={me.user.id} onAction={load} />
              ))}
            </section>
          )}
        </>
      )}
    </div>
  );
}
