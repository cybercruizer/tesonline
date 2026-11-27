/** @type {import('tailwindcss').Config} */
export default {
  content: ["./index.html", "./src/**/*.{ts,tsx}"],
  theme: {
    extend: {
      colors: {
        ink: "#142b2b",
        muted: "#5b6b68",
        canvas: "#f5f8f6",
        line: "#dce6e1",
        teal: {
          50: "#effaf8",
          100: "#d7f2ed",
          500: "#0d9488",
          600: "#0b7f75",
          700: "#08665f",
          900: "#124c48",
        },
      },
      fontFamily: {
        sans: ["'Plus Jakarta Sans'", "Inter", "ui-sans-serif", "system-ui"],
      },
      boxShadow: {
        card: "0 10px 30px rgba(20, 43, 43, 0.05)",
      },
    },
  },
  plugins: [],
};
