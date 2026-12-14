import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  /* config options here */
  watchOptions: {
    pollIntervalMs: 1000,
  },
  cacheComponents: true,
  partialPrefetching: true,
  turbopack: {
    rules: {
      "*.css": {
        loaders: ["@tailwindcss/turbopack"],
        as: "*.css",
      }
    },
  },
  async rewrites() {
    const backendUrl = process.env.POLLUTANT_API_URL;

    if (!backendUrl) {
      throw new Error("Missing POLLUTANT_API_URL");
    }

    return [
      { source: "/api/pollutant/:path*", destination: `${backendUrl}/:path*` },
    ];
  },
};

export default nextConfig;
