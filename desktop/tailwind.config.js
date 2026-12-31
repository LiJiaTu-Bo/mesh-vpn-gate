export default {
  content: ['./index.html', './src/**/*.{vue,ts,tsx}'],
  theme: {
    extend: {
      fontFamily: {
        sans: ['var(--font-sans)'],
        mono: ['var(--font-mono)'],
      },
      borderRadius: {
        xs: 'var(--radius-xs)',
        sm: 'var(--radius-sm)',
        md: 'var(--radius-md)',
        lg: 'var(--radius-lg)',
        xl: 'var(--radius-xl)',
        '2xl': 'var(--radius-2xl)',
      },
      colors: {
        canvas: 'var(--surface-canvas)',
        sidebar: 'var(--surface-sidebar)',
        panel: 'var(--surface-panel)',
        elevated: 'var(--surface-elevated)',
        subtle: 'var(--surface-subtle)',
        primary: 'var(--intent-primary)',
        success: 'var(--intent-success)',
        warning: 'var(--intent-warning)',
        danger: 'var(--intent-danger)',
      },
      boxShadow: {
        panel: 'var(--shadow-panel)',
        dialog: 'var(--shadow-dialog)',
        drawer: 'var(--shadow-drawer)',
      },
    },
  },
  plugins: [],
}
