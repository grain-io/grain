import type { Config } from "tailwindcss";
import { heroui } from "@heroui/react";

const config: Config = {
  content: [
    "./src/**/*.{js,ts,jsx,tsx,mdx}",
    "./node_modules/@heroui/theme/dist/**/*.{js,ts,jsx,tsx}",
  ],
  theme: {
    extend: {},
  },
  darkMode: "class",
  plugins: [
    heroui({
      themes: {
        light: {
          colors: {
            background: "#fafafa",
            foreground: "#18181b",
            primary: {
              DEFAULT: "#2563eb",
              foreground: "#ffffff",
            },
            secondary: {
              DEFAULT: "#71717a",
              foreground: "#ffffff",
            },
            success: {
              DEFAULT: "#10b981",
              foreground: "#ffffff",
            },
            warning: {
              DEFAULT: "#f59e0b",
              foreground: "#ffffff",
            },
            danger: {
              DEFAULT: "#ef4444",
              foreground: "#ffffff",
            },
            default: {
              100: "#e4e4e7",
              200: "#d4d4d8",
              300: "#a1a1aa",
            }
          },
        },
        dark: {
          colors: {
            background: "#09090b",
            foreground: "#fafafa",
            primary: {
              DEFAULT: "#3b82f6",
              foreground: "#ffffff",
            },
            default: {
              100: "#27272a",
              200: "#3f3f46",
            }
          }
        }
      },
    }),
  ],
};

export default config;