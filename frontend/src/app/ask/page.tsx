"use client";

import Link from "next/link";
import { useState } from "react";
import { api, ApiError, type AskResult } from "@/lib/api";
import { ItemCard } from "@/components/ItemCard";

const examples = [
  "who has vinyl they'd trade?",
  "is anyone looking for Pokémon cards?",
  "any first editions in mint condition?",
  "who knows about retro consoles?",
];

export default function AskPage() {
  const [question, setQuestion] = useState("");
  const [result, setResult] = useState<AskResult | null>(null);
  const [error, setError] = useState("");
  const [thinking, setThinking] = useState(false);

  async function ask(text: string) {
    const asked = text.trim();
    if (!asked || thinking) return;

    setQuestion(asked);
    setThinking(true);
    setError("");
    try {
      setResult(await api.ask(asked));
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "could not reach the assistant");
      setResult(null);
    } finally {
      setThinking(false);
    }
  }

  const understood = result
    ? Object.entries(result.interpreted).filter(([, value]) => Boolean(value))
    : [];

  return (
    <div>
      <section className="mb-6">
        <h1 className="serif text-3xl font-bold">Ask the shelves</h1>
        <p className="mt-1 muted">
          Describe what you&apos;re after in your own words. It searches the listings and points
          you at the collectors who have the most of that sort of thing.
        </p>
      </section>

      <form
        className="card mb-4 p-4"
        onSubmit={(e) => {
          e.preventDefault();
          void ask(question);
        }}
      >
        <label className="label" htmlFor="question">
          Your question
        </label>
        <div className="flex flex-col gap-2 sm:flex-row">
          <input
            id="question"
            className="input"
            placeholder="who has a first edition of Dune?"
            maxLength={300}
            value={question}
            onChange={(e) => setQuestion(e.target.value)}
            onKeyDown={(e) => {
              // don't rely on the form's implicit submit, some browsers skip it
              if (e.key === "Enter") {
                e.preventDefault();
                void ask(question);
              }
            }}
          />
          <button className="btn whitespace-nowrap" disabled={thinking || !question.trim()}>
            {thinking ? "looking…" : "Ask"}
          </button>
        </div>

        <div className="mt-3 flex flex-wrap gap-2">
          {examples.map((example) => (
            <button
              key={example}
              type="button"
              onClick={() => void ask(example)}
              className="rounded-full px-3 py-1 text-sm transition"
              style={{ backgroundColor: "var(--green-soft)", color: "var(--green)" }}
            >
              {example}
            </button>
          ))}
        </div>
      </form>

      {error && (
        <p className="card mb-4 p-4 text-sm" style={{ color: "var(--danger, #b3261e)" }}>
          {error}
        </p>
      )}

      {thinking && <p className="muted">reading through the shelves…</p>}

      {result && !thinking && (
        <div className="flex flex-col gap-6">
          {result.source === "claude" ? (
            <section className="card p-5">
              <p className="serif text-lg leading-relaxed">{result.answer}</p>
              {understood.length > 0 && (
                <p className="mt-3 text-sm muted">
                  searched for{" "}
                  {understood.map(([key, value], i) => (
                    <span key={key}>
                      {i > 0 && ", "}
                      <span className="chip">
                        {key === "query" ? "" : `${key}: `}
                        {String(value)}
                      </span>
                    </span>
                  ))}
                </p>
              )}
            </section>
          ) : (
            <section
              className="rounded-lg px-4 py-3 text-sm muted"
              style={{ backgroundColor: "var(--green-soft)", border: "1px dashed var(--line)" }}
            >
              The assistant is off on this deployment, so this is a plain keyword search
              {result.interpreted.query ? ` for “${result.interpreted.query}”` : ""}. Set an
              Anthropic API key on the server to get an answer in words.
            </section>
          )}

          {result.collectors.length > 0 && (
            <section>
              <h2 className="serif mb-1 text-xl font-bold">Who to ask</h2>
              <p className="mb-3 text-sm muted">
                Contact details stay private until a trade is accepted — open a shelf and propose
                a swap to get in touch.
              </p>
              <div className="grid gap-3 sm:grid-cols-2">
                {result.collectors.map((collector) => (
                  <Link
                    key={collector.name}
                    href={`/u/${encodeURIComponent(collector.name)}`}
                    className="card p-4 transition hover:brightness-105"
                  >
                    <p className="font-semibold" style={{ color: "var(--green)" }}>
                      {collector.name}
                    </p>
                    <p className="text-sm muted">
                      {collector.matches} matching {collector.matches === 1 ? "listing" : "listings"}
                      {collector.samples.length > 0 && <> — {collector.samples.join(", ")}</>}
                    </p>
                  </Link>
                ))}
              </div>
            </section>
          )}

          <section>
            <h2 className="serif mb-3 text-xl font-bold">
              {result.items.length > 0 ? "What it found" : "Nothing matched"}
            </h2>
            {result.items.length > 0 ? (
              <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                {result.items.map((item) => (
                  <ItemCard key={item.id} item={item} />
                ))}
              </div>
            ) : (
              <div className="card p-8 text-center">
                <p className="serif text-lg">No listings for that yet.</p>
                <p className="mt-1 text-sm muted">
                  Try wider words, or{" "}
                  <Link href="/new" style={{ color: "var(--green)" }}>
                    list it as wanted
                  </Link>{" "}
                  so someone can find you.
                </p>
              </div>
            )}
          </section>
        </div>
      )}
    </div>
  );
}
