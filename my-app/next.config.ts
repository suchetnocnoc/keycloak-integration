import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  // Ensure we're running on port 3000 in development
  async rewrites() {
    return [];
  },
};

export default nextConfig;
