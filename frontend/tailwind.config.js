/** @type {import('tailwindcss').Config} */
export default {
  content: [
    "./index.html",
    "./src/**/*.{vue,js,ts,jsx,tsx}",
  ],
  theme: {
    extend: {
      colors: {
        brand: {
          dark: '#123F36',
          primary: '#2A6B5C',
          primaryDark: '#123F36',
          gold: '#C49A45',
          goldDark: '#9E782F',
          sand: '#E8DCC4',
          cream: '#F9F6F0',
          border: '#DDD4C0',
          surface: '#FFFFFF',
          muted: '#52665F',
        }
      },
      fontFamily: {
        sans: ['Lexend', 'Plus Jakarta Sans', 'system-ui', 'sans-serif'],
        edu: ['Lexend', 'Plus Jakarta Sans', 'system-ui', 'sans-serif'],
      }
    },
  },
  plugins: [],
}
