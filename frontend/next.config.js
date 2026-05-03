/** @type {import('next').NextConfig} */
const nextConfig = {
  reactStrictMode: true,
  
  // Enable experimental features for better performance
  experimental: {
    typedRoutes: false,
  },
  
  // Image optimization settings
  images: {
    domains: ['localhost', 'picsum.photos'],
    formats: ['image/avif', 'image/webp'],
  },
  
  // Compiler options for production
  compiler: {
    // Remove console logs in production
    removeConsole: process.env.NODE_ENV === 'production',
  },
};

module.exports = nextConfig;