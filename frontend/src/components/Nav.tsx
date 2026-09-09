"use client";

import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { useAuth } from "@/lib/auth";
import { Logo } from "./Logo";

const links = [
  { href: "/", label: "Browse" },
  { href: "/ask", label: "Ask" },
  { href: "/shelf", label: "My shelf" },
  { href: "/saved", label: "Saved" },
  { href: "/trades", label: "Trades" },
];

export function Nav() {
  const { me, loading, logout } = useAuth();
  const pathname = usePathname();
  const router = useRouter();
  const [dark, setDark] = useState(false);

  useEffect(() => {
    const stored = localStorage.getItem("shelf-theme");
    const prefersDark =
      stored === "dark" || (!stored && window.matchMedia("(prefers-color-scheme: dark)").matches);
    setDark(prefersDark);
    document.documentElement.classList.toggle("dark", prefersDark);
  }, []);

  function toggleTheme() {
    const next = !dark;
    setDark(next);
    document.documentElement.classList.toggle("dark", next);
    localStorage.setItem("shelf-theme", next ? "dark" : "light");
  }

  async function handleLogout() {
    await logout();
    router.push("/");
  }

  return (
    <header
      className="sticky top-0 z-20 border-b backdrop-blur"
      style={{ borderColor: "var(--line)", backgroundColor: "color-mix(in srgb, var(--paper) 85%, transparent)" }}
    >
      <nav className="mx-auto flex w-full max-w-6xl flex-wrap items-center gap-x-4 gap-y-2 px-4 py-3">
        <Link href="/" className="flex items-center gap-2" aria-label="Shelf - home">
          <Logo size={30} />
          <span className="serif text-xl font-bold" style={{ color: "var(--green)" }}>
            Shelf
          </span>
        </Link>

        {/* on phones the links drop to their own row and scroll sideways */}
        <div className="order-last flex w-full items-center gap-1 overflow-x-auto sm:order-none sm:w-auto sm:flex-1">
          {links.map((link) => {
            const active = pathname === link.href;
            return (
              <Link
                key={link.href}
                href={link.href}
                className="whitespace-nowrap rounded-full px-3 py-1.5 text-sm transition"
                style={
                  active
                    ? { backgroundColor: "var(--green-soft)", color: "var(--green)", fontWeight: 600 }
                    : { color: "var(--muted)" }
                }
              >
                {link.label}
              </Link>
            );
          })}
        </div>

        <button onClick={toggleTheme} className="btn-ghost !px-3" aria-label="Toggle theme">
          {dark ? "☀" : "☾"}
        </button>

        {loading ? null : me ? (
          <div className="ml-auto flex items-center gap-2 sm:ml-0">
            <Link href="/new" className="btn whitespace-nowrap">
              + List<span className="hidden sm:inline"> an item</span>
            </Link>
            <Link href="/profile" className="btn-ghost">
              {me.user.name}
            </Link>
            <button onClick={handleLogout} className="btn-ghost">
              Log out
            </button>
          </div>
        ) : (
          <div className="flex items-center gap-2">
            <Link href="/login" className="btn-ghost">
              Log in
            </Link>
            <Link href="/register" className="btn">
              Join
            </Link>
          </div>
        )}
      </nav>
    </header>
  );
}
