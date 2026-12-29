/** @type {import('tailwindcss').Config} */
export default {
  darkMode: 'class',
  content: ['./index.html', './src/**/*.{js,ts,jsx,tsx}', './node_modules/streamdown/dist/*.js'],
  theme: {
    extend: {
      colors: {
        background: 'rgb(var(--av-rgb-bg-canvas) / <alpha-value>)',
        border: 'rgb(var(--av-rgb-border-default) / <alpha-value>)',
        fill: {
          DEFAULT: 'var(--fill)',
          subtle: 'var(--fill-subtle)',
          hover: 'var(--fill-hover)',
        },
        surface: 'var(--surface)',
        popover: 'var(--popover)',
        card: 'var(--card)',
        edge: 'var(--edge)',
        sunken: 'var(--sunken)',
        backdrop: 'var(--backdrop)',
        line: 'var(--line)',
        chrome: 'rgb(var(--chrome) / <alpha-value>)',
        'focus-line': 'var(--focus-line)',
        danger: {
          hover: 'var(--danger-hover)',
          soft: 'var(--danger-soft)',
          'soft-hover': 'var(--danger-soft-hover)',
        },
        fg: {
          DEFAULT: 'rgb(var(--fg) / <alpha-value>)',
          body: 'rgb(var(--fg-body) / <alpha-value>)',
          secondary: 'rgb(var(--fg-secondary) / <alpha-value>)',
          muted: 'rgb(var(--fg-muted) / <alpha-value>)',
          faint: 'rgb(var(--fg-faint) / <alpha-value>)',
          disabled: 'rgb(var(--fg-disabled) / <alpha-value>)',
        },
        tint: Object.fromEntries(['red', 'green', 'blue', 'yellow', 'amber', 'purple'].flatMap((hue) => [
          [hue, `var(--tint-${hue})`],
          [`${hue}-strong`, `var(--tint-${hue}-strong)`],
        ])),
        tone: Object.fromEntries(['red', 'green', 'blue', 'yellow', 'amber', 'purple'].flatMap((hue) => [
          [hue, `rgb(var(--tone-${hue}) / <alpha-value>)`],
          [`${hue}-strong`, `rgb(var(--tone-${hue}-strong) / <alpha-value>)`],
        ])),
        scrim: {
          DEFAULT: 'rgb(0 0 0 / 0.5)',
          strong: 'rgb(0 0 0 / 0.65)',
        },
        gray: Object.fromEntries([50, 100, 200, 300, 400, 500, 600, 700, 800, 900, 950].map((step) => [step, `rgb(var(--studio-gray-${step}) / <alpha-value>)`])),
        blue: Object.fromEntries([50, 100, 200, 300, 400, 500, 600, 700, 800, 900, 950].map((step) => [step, `rgb(var(--av-rgb-${step <= 100 ? 'brand-primary-soft' : 'brand-primary'}) / <alpha-value>)`])),
        foreground: 'rgb(var(--av-rgb-text-strong) / <alpha-value>)',
        input: 'rgb(var(--av-rgb-border-control) / <alpha-value>)',
        muted: {
          DEFAULT: 'rgb(var(--av-rgb-bg-surface-muted) / <alpha-value>)',
          foreground: 'rgb(var(--av-rgb-text-muted) / <alpha-value>)',
        },
        primary: {
          DEFAULT: 'rgb(var(--av-rgb-brand-primary) / <alpha-value>)',
          foreground: 'rgb(var(--av-rgb-text-inverse) / <alpha-value>)',
        },
        sidebar: {
          DEFAULT: 'hsl(var(--sidebar) / <alpha-value>)',
          foreground: 'hsl(var(--sidebar-foreground) / <alpha-value>)',
        },
      },
      boxShadow: { float: 'var(--shadow-float)' },
      fontFamily: {
        sans: ['var(--font-ui-sans)'],
        mono: ['var(--font-mono)'],
      },
    },
  },
  plugins: [],
}
