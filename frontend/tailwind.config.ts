import type { Config } from 'tailwindcss'

export default {
  darkMode: 'class',
  theme: {
    extend: {
      colors: {
        primary: '#e53847',
        'background-light': '#f8f6f6',
        'background-dark': '#211113',
      },
      fontFamily: {
        display: ['Inter', 'sans-serif'],
      },
      borderRadius: {
        DEFAULT: '0.5rem',
        lg: '1rem',
        xl: '1.5rem',
        full: '9999px',
      },
    },
  },
} satisfies Partial<Config>
<!-- gogreen-132 -->
<!-- gogreen-148 -->
