"use client";

import Link from "next/link";
import { useParams, useRouter } from "next/navigation";
import { useCallback, useEffect, useState } from "react";
import { api, ApiError, type Item } from "@/lib/api";
import { loginHref, useAuth } from "@/lib/auth";
import { isDemo, withoutNotice } from "@/lib/demo";

export default function ItemPage() {
  const params = useParams<{ id: string }>();
  const id = Number(params.id);
  const router = useRouter();
  const { me } = useAuth();

  const [item, setItem] = useState<Item | null>(null);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(true);

  // trade proposal
  const [myItems, setMyItems] = useState<Item[]>([]);
  const [offeredId, setOfferedId] = useState<number | null>(null);
  const [message, setMessage] = useState("");
  const [proposing, setProposing] = useState(false);
  const [proposalError, setProposalError] = useState("");
  const [proposed, setProposed] = useState(false);

  const load = useCallback(async () => {
    try {
      setItem(await api.item(id));
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "could not load this item");
    } finally {
      setLoading(false);
    }
  }, [id]);

  useEffect(() => {
    if (Number.isFinite(id)) void load();
  }, [id, load]);

  useEffect(() => {
    if (!me) return;
    void api
      .items({ mine: true, shelf: "offer" })
      .then((items) => setMyItems(items.filter((i) => !i.traded)))
      .catch(() => {});
  }, [me]);

  if (loading) return <p className="muted">loading…</p>;
  if (error || !item) return <p className="muted">{error || "not found"}</p>;

  const isMine = me?.user.id === item.ownerId;

  async function toggleSave() {
    if (!me || !item) return;
    if (item.saved) {
      await api.unsave(item.id);
    } else {
      await api.save(item.id);
    }
    void load();
  }

  async function remove() {
    if (!item) return;
    if (!confirm("Delete this listing?")) return;
    await api.deleteItem(item.id);
    router.push("/shelf");
  }

  async function propose(e: React.FormEvent) {
    e.preventDefault();
    if (!offeredId || !item) return;
    setProposing(true);
    setProposalError("");
    try {
      await api.proposeTrade({ offeredItemId: offeredId, wantedItemId: item.id, message });
      setProposed(true);
    } catch (err) {
      setProposalError(err instanceof ApiError ? err.message : "could not send the offer");
    } finally {
      setProposing(false);
    }
  }

  return (
    <div className="grid gap-6 lg:grid-cols-3">
      <article className="card p-6 lg:col-span-2">
        {isDemo(item) && (
          <div
            className="mb-4 rounded-lg px-4 py-3 text-sm"
            style={{ backgroundColor: "var(--green-soft)", border: "1px dashed var(--line)" }}
          >
            <b>Demo listing.</b> Generated sample data used to fill the site for testing — there is
            no real item and no real collector behind it.
          </div>
        )}

        <div className="mb-3 flex flex-wrap items-center gap-2">
          <span className="chip">
            {item.category.emoji} {item.category.name}
          </span>
          {item.shelf === "wanted" && <span className="chip">looking for this</span>}
          {item.traded && <span className="chip">already traded</span>}
        </div>

        <h1 className="serif text-3xl font-bold">{item.title}</h1>

        <p className="mt-2 text-sm muted">
          listed by{" "}
          <Link href={`/u/${item.ownerName}`} className="underline">
            {item.ownerName}
          </Link>{" "}
          · condition: {item.condition}
        </p>

        {withoutNotice(item.description) && (
          <p className="mt-4 whitespace-pre-wrap">{withoutNotice(item.description)}</p>
        )}

        {item.tags.length > 0 && (
          <div className="mt-4 flex flex-wrap gap-2">
            {item.tags.map((tag) => (
              <span key={tag} className="chip">
                #{tag}
              </span>
            ))}
          </div>
        )}

        {isMine && (
          <div className="mt-6 flex gap-2 border-t pt-4" style={{ borderColor: "var(--line)" }}>
            <Link href={`/items/${item.id}/edit`} className="btn-ghost">
              Edit
            </Link>
            <button onClick={remove} className="btn-danger">
              Delete
            </button>
          </div>
        )}
      </article>

      <aside className="card h-fit p-6">
        {!me ? (
          <>
            <h2 className="serif text-lg font-semibold">Want this?</h2>
            <p className="mt-1 text-sm muted">
              Log in to offer a swap or save it for later — you&apos;ll come straight back here.
            </p>
            <Link href={loginHref(`/items/${item.id}`)} className="btn mt-4 w-full">
              Log in
            </Link>
            <Link href={`/register?next=${encodeURIComponent(`/items/${item.id}`)}`} className="btn-ghost mt-2 w-full">
              Create an account
            </Link>
          </>
        ) : isMine ? (
          <>
            <h2 className="serif text-lg font-semibold">This is yours</h2>
            <p className="mt-1 text-sm muted">
              Offers from other collectors show up under Trades.
            </p>
            <Link href="/trades" className="btn-ghost mt-4 w-full">
              See your trades
            </Link>
          </>
        ) : proposed ? (
          <>
            <h2 className="serif text-lg font-semibold">Offer sent 🎉</h2>
            <p className="mt-1 text-sm muted">
              If {item.ownerName} accepts, you&apos;ll both see each other&apos;s contact details.
            </p>
            <Link href="/trades" className="btn mt-4 w-full">
              Follow it in Trades
            </Link>
          </>
        ) : item.traded ? (
          <>
            <h2 className="serif text-lg font-semibold">Already traded</h2>
            <p className="mt-1 text-sm muted">This one found a new home.</p>
          </>
        ) : (
          <>
            <h2 className="serif text-lg font-semibold">Offer a swap</h2>
            <p className="mt-1 text-sm muted">Pick something of yours to trade for it.</p>

            {myItems.length === 0 ? (
              <div className="mt-4">
                <p className="text-sm muted">You have nothing on offer yet.</p>
                <Link href="/new" className="btn mt-3 w-full">
                  List an item first
                </Link>
              </div>
            ) : (
              <form onSubmit={propose} className="mt-4 space-y-3">
                <div>
                  <label className="label" htmlFor="offered">
                    You give
                  </label>
                  <select
                    id="offered"
                    className="input"
                    value={offeredId ?? ""}
                    onChange={(e) => setOfferedId(Number(e.target.value))}
                    required
                  >
                    <option value="">choose one of yours…</option>
                    {myItems.map((mine) => (
                      <option key={mine.id} value={mine.id}>
                        {mine.title}
                      </option>
                    ))}
                  </select>
                </div>

                <div>
                  <label className="label" htmlFor="message">
                    Message <span className="font-normal">(optional)</span>
                  </label>
                  <textarea
                    id="message"
                    className="input"
                    rows={3}
                    maxLength={500}
                    placeholder="hi! would you swap?"
                    value={message}
                    onChange={(e) => setMessage(e.target.value)}
                  />
                </div>

                {proposalError && (
                  <p className="text-sm" style={{ color: "var(--plum)" }}>
                    {proposalError}
                  </p>
                )}

                <button type="submit" className="btn w-full" disabled={proposing || !offeredId}>
                  {proposing ? "sending…" : "Send offer"}
                </button>
              </form>
            )}

            <button onClick={toggleSave} className="btn-ghost mt-3 w-full">
              {item.saved ? "♥ Saved" : "♡ Save for later"}
            </button>
          </>
        )}
      </aside>
    </div>
  );
}
