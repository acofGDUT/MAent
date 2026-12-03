/** @type {import('tailwindcss').Config} */
module.exports = {
  content: [
    'miniprogram/**/*.{wxml,ts,js}',
  ],
  corePlugins: {
    preflight: false,
    container: false,
    // 含 `filter: var(--tw-…` 的行长句在 weapp 构建链上可能被截断，导致 app.wxss 出现非法残片（如 `(--tw-grayscale) var…`）
    filter: false,
    invert: false,
    ringWidth: false,
    ringColor: false,
    ringOpacity: false,
    ringOffsetWidth: false,
    ringOffsetColor: false,
    transitionProperty: false,
    transitionDuration: false,
    transitionDelay: false,
    transitionTimingFunction: false,
  },
  plugins: [
    // 放在 Tailwind 体系内生成，避免与 weapp 构建链在 app.wxss 里二次插入 `page{}` 导致 WXSS 截断、编译失败
    function ({ addBase }) {
      addBase({
        page: {
          '--color-primary': '#EA8094',
          '--color-primary-light': '#FFF0F3',
          '--color-gold': '#D4B06A',
          '--color-gold-light': 'rgba(212, 176, 106, 0.45)',
          '--color-dark-bg': '#040202',
          '--color-dark-sky': '#0D1B2A',
          '--color-text-primary': '#333333',
          '--color-text-secondary': '#999999',
          '--color-text-on-dark': '#FFFFFF',
          '--color-text-link': '#D4A574',
          '--color-success': '#52C41A',
          '--color-error': '#FF4D4F',
          '--color-warning': '#FAAD14',
        },
      })
    },
  ],
};
