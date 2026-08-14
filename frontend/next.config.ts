import type { NextConfig } from "next";

// The browser always talks to /api on this same origin, and Next forwards it to
// the Go API. That keeps the session cookie first-party everywhere - no CORS,
// and no third-party-cookie blocking (Safari drops those entirely, which would
// have broken login for anyone on an iPhone).
const apiOrigin = process.env.API_ORIGIN ?? "http://localhost:8080";

const nextConfig: NextConfig = {
  async rewrites() {
    return [
      {
        source: "/api/:path*",
        destination: `${apiOrigin}/api/:path*`,
      },
    ];
  },
};

export default nextConfig;
