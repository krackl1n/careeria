import type { Config } from "tailwindcss";

const config: Config = {
  darkMode: "class",
  content: [
    "./src/pages/**/*.{js,ts,jsx,tsx,mdx}",
    "./src/components/**/*.{js,ts,jsx,tsx,mdx}",
    "./src/features/**/*.{js,ts,jsx,tsx,mdx}",
    "./src/app/**/*.{js,ts,jsx,tsx,mdx}",
  ],
  theme: {
    extend: {
      colors: {
        background: "rgb(var(--background) / <alpha-value>)",
        foreground: "rgb(var(--foreground) / <alpha-value>)",
        muted: "rgb(var(--muted) / <alpha-value>)",
        "muted-foreground": "rgb(var(--muted-foreground) / <alpha-value>)",
        input: "rgb(var(--input) / <alpha-value>)",
        border: "rgb(var(--border) / <alpha-value>)",
        card: "rgb(var(--background) / <alpha-value>)",
        "card-foreground": "rgb(var(--foreground) / <alpha-value>)",
        popover: "rgb(var(--background) / <alpha-value>)",
        "popover-foreground": "rgb(var(--foreground) / <alpha-value>)",
        accent: "rgb(var(--muted) / <alpha-value>)",
        "accent-foreground": "rgb(var(--foreground) / <alpha-value>)",
        secondary: "rgb(var(--muted) / <alpha-value>)",
        "secondary-foreground": "rgb(var(--foreground) / <alpha-value>)",
        primary: "#2563eb",
        ring: "#3b82f6",
        destructive: "#be123c",
        "primary-foreground": "#fff",
        "destructive-foreground": "#fff",
        brand: {
          50: "#eff6ff",
          100: "#dbeafe",
          200: "#bfdbfe",
          300: "#93c5fd",
          400: "#60a5fa",
          500: "#3b82f6",
          600: "#2563eb",
          700: "#1d4ed8",
          800: "#1e40af",
          900: "#1e3a8a",
          950: "#172554",
        },
        sidebar: {
          DEFAULT: "#151f32",
          hover: "#1e2c45",
          border: "#253451",
          muted: "#94a3b8",
        },
        emeraldAction: {
          DEFAULT: "#0b7a53",
          hover: "#096343",
        },
      },
      fontFamily: {
        sans: [
          "Inter",
          "-apple-system",
          "BlinkMacSystemFont",
          "Segoe UI",
          "Roboto",
          "sans-serif",
        ],
        mono: [
          "JetBrains Mono",
          "Fira Code",
          "ui-monospace",
          "SFMono-Regular",
          "monospace",
        ],
      },
      boxShadow: {
        card: "0 1px 3px 0 rgba(15, 23, 42, 0.06), 0 1px 2px -1px rgba(15, 23, 42, 0.04)",
        elevated: "0 12px 32px -8px rgba(15, 23, 42, 0.14)",
      },
    },
  },
  plugins: [require("tailwindcss-animate")],
};

export default config;
