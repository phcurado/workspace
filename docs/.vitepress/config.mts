import { defineConfig } from "vitepress";

const base = process.env.DOCS_BASE || "/workspace/";

export default defineConfig({
  title: "workspace",
  description: "Project discovery and dependency graphs for monorepos",
  base,
  cleanUrls: true,
  head: [
    ["link", { rel: "icon", type: "image/png", href: `${base}logo.png` }],
  ],
  themeConfig: {
    logo: "/logo.png",
    search: {
      provider: "local",
    },
    nav: [
      { text: "Quick Start", link: "/getting-started" },
      { text: "Commands", link: "/commands" },
      { text: "Configuration", link: "/configuration" },
      { text: "Languages", link: "/languages" },
    ],
    sidebar: [
      {
        text: "Guide",
        items: [
          { text: "Quick Start", link: "/getting-started" },
          { text: "Commands", link: "/commands" },
          { text: "Configuration", link: "/configuration" },
          { text: "Languages", link: "/languages" },
          { text: "CI / CD", link: "/ci" },
        ],
      },
    ],
    socialLinks: [
      { icon: "github", link: "https://github.com/phcurado/workspace" },
    ],
    editLink: {
      pattern: "https://github.com/phcurado/workspace/edit/main/docs/:path",
      text: "Edit this page on GitHub",
    },
    footer: {
      message: "Released under the MIT License.",
    },
  },
});
