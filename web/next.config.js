/** @type {import('next').NextConfig} */
const nextConfig = {
  reactStrictMode: true,
  swcMinify: true,

  // API proxy configuration
  // Client-side API calls go to the Next.js dev server (port 3000), which proxies
  // to the actual backend via this rewrite. The destination MUST include :path* to
  // forward the request path to the backend service.
  async rewrites() {
    return [
      {
        source: '/api/:path*',
        destination: 'http://localhost:8080/api/:path*',
      },
    ];
  },

  // Environment variables
  env: {
    NEXT_PUBLIC_APP_NAME: 'GPUkubeAI',
    NEXT_PUBLIC_APP_VERSION: '0.1.0',
  },

  // Disable strict mode in development for better debugging
  compiler: {
    removeConsole: process.env.NODE_ENV === 'production',
  },
};

module.exports = nextConfig;
