import { readFileSync } from 'node:fs'
import { defineConfig } from 'vitepress'

const repo = 'https://github.com/nouvenir/t3pulse'

const logo = 'data:image/svg+xml;base64,' + readFileSync(new URL('../assets/pulse.svg', import.meta.url), 'base64')

const guides = {
  text: 'Guides',
  items: [
    { text: 'Follow individual projects', link: '/projects' },
    { text: 'Only alert me for input', link: '/preferences' },
    { text: 'Open a thread on your phone', link: '/threads' },
    { text: 'Run in the background', link: '/background' },
  ],
}

const reference = {
  text: 'Reference',
  items: [
    { text: 'Commands', link: '/cli' },
    { text: 'Configuration', link: '/configuration' },
  ],
}

export default defineConfig({
  head: [['link', { rel: 'icon', href: logo }]],
  title: 't3pulse',
  description: 'Get phone alerts from T3 Code through ntfy.',
  base: '/t3pulse/',
  srcExclude: ['agents/**', 'designs/**', 'adr/**', 'acceptance.md'],
  transformPageData(page) {
    if (page.relativePath === 'index.md') {
      return { title: 'Know when T3 Code needs you', frontmatter: { ...page.frontmatter, layout: 'page', sidebar: false } }
    }
  },
  markdown: {
    anchor: { slugify: text => text.toLowerCase().replace(/[^a-z0-9 _-]/g, '').replace(/ /g, '-') },
    config(md) {
      const renderImage = md.renderer.rules.image!
      md.renderer.rules.image = (tokens, idx, options, env, self) => {
        const image = tokens[idx]
        const src = image.attrGet('src')
        if (src?.includes('ntfy-')) image.attrSet('loading', 'lazy')
        if (src?.includes('notification-examples')) image.attrSet('fetchpriority', 'high')
        return renderImage(tokens, idx, options, env, self)
      }
      const normalize = md.normalizeLink
      md.normalizeLink = href => {
        if (href.startsWith('../deploy/')) return repo + '/blob/main/' + href.slice(3)
        if (href.startsWith('acceptance.md')) return repo + '/blob/main/docs/' + href
        return normalize(href)
      }
    },
  },
  themeConfig: {
    logo,
    search: { provider: 'local' },
    socialLinks: [{ icon: 'github', link: repo }],
    nav: [
      { text: 'Documentation', link: '/documentation' },
      guides,
      reference,
      { text: 'Contribute', link: '/development' },
    ],
    sidebar: [
      { text: 'Get started', items: [
        { text: 'Documentation', link: '/documentation' },
        { text: 'Set up with an AI agent', link: '/agent-setup' },
        { text: 'Quick start', link: '/quick-start' },
        { text: 'Installation', link: '/installation' },
        { text: 'How alerts work', link: '/concepts' },
      ] },
      guides,
      { text: 'Deployment', collapsed: false, items: [
        { text: 'Public and reserved topics', link: '/deployment' },
        { text: 'Self-hosted ntfy', link: '/self-hosting' },
        { text: 'Cloudflare Tunnel', link: '/tunnel' },
      ] },
      { text: 'Troubleshooting', collapsed: false, items: [
        { text: 'Diagnostics', link: '/diagnostics' },
        { text: 'iPhone notifications', link: '/iphone' },
        { text: 'Android notifications', link: '/android' },
        { text: 'Backup and recovery', link: '/recovery' },
      ] },
      reference,
      { text: 'Development', items: [
        { text: 'Architecture', link: '/architecture' },
        { text: 'Contributing', link: '/development' },
        { text: 'Testing', link: '/testing' },
        { text: 'Add a notification type', link: '/add-notification' },
      ] },
    ],
  },
})
