import { defineConfig } from "vitepress"

const repo = "https://github.com/bzdvdn/speckeep"

const enSidebar = [
  {
    text: "Guide",
    items: [
      { text: "Overview", link: "/en/overview" },
      { text: "Proof Cards", link: "/en/positioning" },
      { text: "Workflow Model", link: "/en/workflow" },
      { text: "CLI Reference", link: "/en/cli" },
      { text: "Examples & Recipes", link: "/en/examples" },
      { text: "FAQ", link: "/en/faq" },
    ],
  },
  {
    text: "Reference",
    items: [
      { text: "Architecture", link: "/en/architecture" },
      { text: "Agents", link: "/en/agents" },
      { text: "Language & Config", link: "/en/language-and-config" },
      { text: "Glossary", link: "/en/glossary" },
      { text: "Roadmap", link: "/en/roadmap" },
      { text: "Self-Hosting", link: "/en/self-hosting" },
    ],
  },
]

const ruSidebar = [
  {
    text: "Руководство",
    items: [
      { text: "Обзор", link: "/ru/overview" },
      { text: "Proof Cards", link: "/ru/positioning" },
      { text: "Модель workflow", link: "/ru/workflow" },
      { text: "Справочник CLI", link: "/ru/cli" },
      { text: "Примеры и рецепты", link: "/ru/examples" },
      { text: "FAQ", link: "/ru/faq" },
    ],
  },
  {
    text: "Справочник",
    items: [
      { text: "Архитектура", link: "/ru/architecture" },
      { text: "Агенты", link: "/ru/agents" },
      { text: "Язык и конфигурация", link: "/ru/language-and-config" },
      { text: "Глоссарий", link: "/ru/glossary" },
      { text: "Roadmap", link: "/ru/roadmap" },
      { text: "Self-hosting", link: "/ru/self-hosting" },
    ],
  },
]

const enV1Sidebar = enSidebar.map((group) => ({
  ...group,
  items: group.items.map((item) => ({
    ...item,
    link: item.link.replace(/^\/en\//, "/v1/en/"),
  })),
}))

const ruV1Sidebar = ruSidebar.map((group) => ({
  ...group,
  items: group.items.map((item) => ({
    ...item,
    link: item.link.replace(/^\/ru\//, "/v1/ru/"),
  })),
}))

export default defineConfig({
  base: "/speckeep/",
  title: "speckeep",
  description: "Proof Cards: task-first development for coding agents — one card, checked evidence, history beside the code",
  lastUpdated: true,
  sitemap: { hostname: "https://bzdvdn.github.io/speckeep/" },
  head: [["meta", { name: "theme-color", content: "#3c8772" }]],
  themeConfig: {
    socialLinks: [{ icon: "github", link: repo }],
    search: { provider: "local" },
    editLink: {
      pattern: `${repo}/edit/master/docs/:path`,
      text: "Edit this page on GitHub",
    },
    footer: {
      message: "Released under the MIT License.",
      copyright: "Copyright © 2026 speckeep",
    },
  },
  locales: {
    en: {
      label: "English",
      lang: "en",
      link: "/en/",
      themeConfig: {
        nav: [
          { text: "Guide", link: "/en/overview" },
          { text: "CLI", link: "/en/cli" },
          { text: "Examples", link: "/en/examples" },
          { text: "Agents", link: "/en/agents" },
          {
            text: "Version",
            items: [
              { text: "2.x (current)", link: "/en/" },
              { text: "1.x (legacy)", link: "/v1/en/" },
            ],
          },
          { text: "GitHub", link: repo },
        ],
        sidebar: {
          "/en/": enSidebar,
          "/v1/en/": enV1Sidebar,
        },
        outline: { label: "On this page" },
        editLink: { pattern: `${repo}/edit/master/docs/:path`, text: "Edit this page on GitHub" },
      },
    },
    ru: {
      label: "Русский",
      lang: "ru",
      link: "/ru/",
      themeConfig: {
        nav: [
          { text: "Руководство", link: "/ru/overview" },
          { text: "CLI", link: "/ru/cli" },
          { text: "Примеры", link: "/ru/examples" },
          { text: "Агенты", link: "/ru/agents" },
          {
            text: "Версия",
            items: [
              { text: "2.x (текущая)", link: "/ru/" },
              { text: "1.x (legacy)", link: "/v1/ru/" },
            ],
          },
          { text: "GitHub", link: repo },
        ],
        sidebar: {
          "/ru/": ruSidebar,
          "/v1/ru/": ruV1Sidebar,
        },
        outline: { label: "На этой странице" },
        editLink: { pattern: `${repo}/edit/master/docs/:path`, text: "Изменить страницу на GitHub" },
      },
    },
  },
})
