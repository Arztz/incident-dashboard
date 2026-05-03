import type { Config } from 'tailwindcss';

const config: Config = {
  content: [
    './pages/**/*.{js,ts,jsx,tsx,mdx}',
    './components/**/*.{js,ts,jsx,tsx,mdx}',
    './app/**/*.{js,ts,jsx,tsx,mdx}',
  ],
  theme: {
    extend: {
      colors: {
        // Core theme colors
        background: 'var(--background)',
        'background-secondary': 'var(--background-secondary)',
        'background-tertiary': 'var(--background-tertiary)',
        foreground: 'var(--foreground)',
        'foreground-secondary': 'var(--foreground-secondary)',
        'foreground-muted': 'var(--foreground-muted)',
        
        // Card & surface colors
        card: {
          DEFAULT: 'var(--card)',
          hover: 'var(--card-hover)',
          border: 'var(--card-border)',
        },
        
        // Border colors
        border: {
          DEFAULT: 'var(--border)',
          hover: 'var(--border-hover)',
        },
        
        // Input colors
        input: {
          DEFAULT: 'var(--input)',
          background: 'var(--input-background)',
        },
        
        // Primary action colors
        primary: {
          DEFAULT: 'var(--primary)',
          foreground: 'var(--primary-foreground)',
          hover: 'var(--primary-hover)',
          active: 'var(--primary-active)',
        },
        
        // Secondary colors
        secondary: {
          DEFAULT: 'var(--secondary)',
          foreground: 'var(--secondary-foreground)',
          hover: 'var(--secondary-hover)',
        },
        
        // Destructive colors
        destructive: {
          DEFAULT: 'var(--destructive)',
          foreground: 'var(--destructive-foreground)',
          hover: 'var(--destructive-hover)',
        },
        
        // Link colors
        link: 'var(--link)',
        ghost: 'var(--ghost)',
        
        // Status colors
        status: {
          open: {
            DEFAULT: 'var(--status-open)',
            bg: 'var(--status-open-bg)',
            border: 'var(--status-open-border)',
          },
          investigating: {
            DEFAULT: 'var(--status-investigating)',
            bg: 'var(--status-investigating-bg)',
            border: 'var(--status-investigating-border)',
          },
          resolved: {
            DEFAULT: 'var(--status-resolved)',
            bg: 'var(--status-resolved-bg)',
            border: 'var(--status-resolved-border)',
          },
        },
        
        // Priority colors
        priority: {
          urgent: {
            DEFAULT: 'var(--priority-urgent)',
            bg: 'var(--priority-urgent-bg)',
            text: 'var(--priority-urgent-text)',
          },
          normal: {
            DEFAULT: 'var(--priority-normal)',
            bg: 'var(--priority-normal-bg)',
            text: 'var(--priority-normal-text)',
          },
        },
        
        // Severity colors
        severity: {
          critical: {
            DEFAULT: 'var(--severity-critical)',
            bg: 'var(--severity-critical-bg)',
            border: 'var(--severity-critical-border)',
          },
          high: {
            DEFAULT: 'var(--severity-high)',
            bg: 'var(--severity-high-bg)',
            border: 'var(--severity-high-border)',
          },
          medium: {
            DEFAULT: 'var(--severity-medium)',
            bg: 'var(--severity-medium-bg)',
            border: 'var(--severity-medium-border)',
          },
          low: {
            DEFAULT: 'var(--severity-low)',
            bg: 'var(--severity-low-bg)',
            border: 'var(--severity-low-border)',
          },
        },
        
        // Semantic colors
        success: {
          DEFAULT: 'var(--success)',
          bg: 'var(--success-bg)',
          text: 'var(--success-text)',
        },
        warning: {
          DEFAULT: 'var(--warning)',
          bg: 'var(--warning-bg)',
          text: 'var(--warning-text)',
        },
        error: {
          DEFAULT: 'var(--error)',
          bg: 'var(--error-bg)',
          text: 'var(--error-text)',
        },
        info: {
          DEFAULT: 'var(--info)',
          bg: 'var(--info-bg)',
          text: 'var(--info-text)',
        },
        
        // Accent colors
        accent: {
          DEFAULT: 'var(--accent)',
          bg: 'var(--accent-bg)',
          text: 'var(--accent-text)',
        },
        highlight: {
          DEFAULT: 'var(--highlight)',
          bg: 'var(--highlight-bg)',
        },
      },
      
      fontFamily: {
        sans: ['Inter', '-apple-system', 'BlinkMacSystemFont', 'Segoe UI', 'Roboto', 'sans-serif'],
        mono: ['JetBrains Mono', 'Fira Code', 'SF Mono', 'Consolas', 'monospace'],
      },
      
      fontSize: {
        xs: ['0.75rem', { lineHeight: '1rem' }],
        sm: ['0.875rem', { lineHeight: '1.25rem' }],
        base: ['1rem', { lineHeight: '1.5rem' }],
        lg: ['1.125rem', { lineHeight: '1.75rem' }],
        xl: ['1.25rem', { lineHeight: '1.75rem' }],
        '2xl': ['1.5rem', { lineHeight: '2rem' }],
        '3xl': ['1.875rem', { lineHeight: '2.25rem' }],
        '4xl': ['2.25rem', { lineHeight: '2.5rem' }],
      },
      
      spacing: {
        '0': '0',
        '1': '0.25rem',
        '2': '0.5rem',
        '3': '0.75rem',
        '4': '1rem',
        '5': '1.25rem',
        '6': '1.5rem',
        '8': '2rem',
        '10': '2.5rem',
        '12': '3rem',
        '16': '4rem',
        '20': '5rem',
        '24': '6rem',
      },
      
      borderRadius: {
        sm: '6px',
        DEFAULT: '8px',
        md: '8px',
        lg: '12px',
        xl: '16px',
        full: '9999px',
      },
      
      boxShadow: {
        card: '0 1px 3px rgba(0, 0, 0, 0.1)',
        'card-hover': '0 4px 12px rgba(0, 0, 0, 0.1)',
        elevated: '0 4px 6px -1px rgba(0, 0, 0, 0.1), 0 2px 4px -2px rgba(0, 0, 0, 0.1)',
        modal: '0 25px 50px -12px rgba(0, 0, 0, 0.25)',
      },
      
      transitionDuration: {
        fast: '150ms',
        normal: '200ms',
        slow: '300ms',
      },
      
      transitionTimingFunction: {
        spring: 'cubic-bezier(0.34, 1.56, 0.64, 1)',
      },
      
      animation: {
        shimmer: 'shimmer 1.5s infinite',
        spin: 'spin 0.8s linear infinite',
      },
      
      keyframes: {
        shimmer: {
          '0%': { backgroundPosition: '-200% 0' },
          '100%': { backgroundPosition: '200% 0' },
        },
      },
    },
  },
  plugins: [],
};

export default config;