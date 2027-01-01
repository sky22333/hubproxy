import { defineConfig } from 'vitepress'
import llmstxt from 'vitepress-plugin-llms'

export default defineConfig({
  vite: {
    // Generate llms.txt, llms-full.txt and per-page .md from the canonical
    // Chinese docs; English pages are mirrored under /en and would duplicate them.
    plugins: [llmstxt({ ignoreFiles: ['en/**'] })],
  },
  title: 'HubProxy',
  description: 'Docker 与 GitHub 加速代理服务文档',
  lang: 'zh-CN',
  outDir: 'dist',
  srcExclude: ['**/README.md'],
  buildConcurrency: 8,
  appearance: true,
  cleanUrls: false,
  sitemap: {
    hostname: 'https://docs.52013120.xyz',
  },
  head: [
    ['link', { rel: 'icon', type: 'image/svg+xml', href: '/favicon.svg' }],
    ['meta', { name: 'theme-color', content: '#2563eb' }],
  ],
  markdown: {
    theme: {
      light: 'github-light',
      dark: 'github-dark',
    },
    externalLinks: { target: '_blank', rel: 'noopener noreferrer' },
  },
  themeConfig: {
    logo: { light: '/logo.svg', dark: '/logo-dark.svg', alt: 'HubProxy' },
    logoLink: '/',
    socialLinks: [
      { icon: 'github', link: 'https://github.com/sky22333/hubproxy', ariaLabel: 'GitHub' },
    ],
    editLink: {
      pattern: 'https://github.com/sky22333/hubproxy/edit/main/docs/:path',
    },
    externalLinkIcon: true,
    search: {
      provider: 'local',
      options: {
        detailedView: true,
        translations: {
          button: { buttonText: '搜索文档', buttonAriaLabel: '搜索文档' },
          modal: {
            displayDetails: '显示详细列表',
            resetButtonTitle: '清除搜索条件',
            backButtonTitle: '返回上一页',
            noResultsText: '找不到相关结果',
            footer: {
              selectText: '选择',
              selectKeyAriaLabel: '回车',
              navigateText: '切换',
              navigateUpKeyAriaLabel: '上一个',
              navigateDownKeyAriaLabel: '下一个',
              closeText: '关闭',
              closeKeyAriaLabel: 'Esc',
            },
          },
        },
      },
    },
  },
  locales: {
    root: {
      label: '简体中文',
      lang: 'zh-CN',
      title: 'HubProxy 文档',
      description: 'Docker 与 GitHub 加速代理服务的官方文档，涵盖部署、配置与安全实践。',
      markdown: {
        container: {
          infoLabel: '说明',
          noteLabel: '注意',
          tipLabel: '提示',
          warningLabel: '注意',
          dangerLabel: '危险',
          detailsLabel: '详细信息',
          importantLabel: '重要',
          cautionLabel: '小心',
        },
        codeCopyButton: {
          tooltipText: '复制代码',
          copiedText: '已复制',
        },
      },
      themeConfig: {
        nav: [
          { text: '指南', link: '/guides/docker-mirror/', activeMatch: '/guides/' },
          { text: '部署', link: '/deployment/architecture/', activeMatch: '/deployment/' },
          { text: '配置', link: '/configuration/reference/', activeMatch: '/configuration/' },
          { text: '常见问题', link: '/faq/' },
        ],
        sidebar: [
          { text: '简介', link: '/' },
          {
            text: '快速开始',
            collapsed: false,
            items: [
              { text: '快速开始', link: '/getting-started/quick-start/' },
              { text: '系统安装', link: '/getting-started/install/' },
            ],
          },
          {
            text: '部署',
            collapsed: true,
            items: [
              { text: '推荐部署架构', link: '/deployment/architecture/' },
              { text: 'Docker 部署', link: '/deployment/docker/' },
              { text: '反向代理', link: '/deployment/reverse-proxy/' },
            ],
          },
          {
            text: '使用指南',
            collapsed: true,
            items: [
              { text: 'Docker 镜像加速', link: '/guides/docker-mirror/' },
              { text: 'Docker 镜像源', link: '/guides/docker-mirror-sources/' },
              { text: 'GitHub 加速', link: '/guides/github-proxy/' },
              { text: 'Hugging Face 加速', link: '/guides/huggingface/' },
              { text: 'Kubernetes 与 containerd', link: '/guides/kubernetes-containerd/' },
              { text: 'NAS 配置', link: '/guides/nas/' },
              { text: '离线镜像包', link: '/guides/offline-images/' },
              { text: '传输特性', link: '/guides/capabilities/' },
              { text: '二次开发与构建', link: '/guides/development/' },
            ],
          },
          {
            text: '配置',
            collapsed: true,
            items: [
              { text: 'config.toml 参考', link: '/configuration/reference/' },
              { text: '环境变量', link: '/configuration/environment/' },
            ],
          },
          {
            text: '安全',
            collapsed: true,
            items: [
              { text: '安全概述', link: '/security/overview/' },
              { text: 'IP 信任机制', link: '/security/ip-trust/' },
            ],
          },
          { text: '常见问题', link: '/faq/' },
        ],
        outline: { level: [2, 3], label: '本页目录' },
        docFooter: { prev: '上一页', next: '下一页' },
        editLink: {
          pattern: 'https://github.com/sky22333/hubproxy/edit/main/docs/:path',
          text: '在 GitHub 上编辑此页',
        },
        darkModeSwitchLabel: '外观',
        lightModeSwitchTitle: '切换到浅色模式',
        darkModeSwitchTitle: '切换到深色模式',
        sidebarMenuLabel: '菜单',
        returnToTopLabel: '回到顶部',
        langMenuLabel: '语言',
        skipToContentLabel: '跳到主要内容',
        footer: {
          message: '基于 MIT 许可证发布',
          copyright: 'Copyright © HubProxy',
        },
      },
    },
    en: {
      label: 'English',
      lang: 'en-US',
      link: '/en/',
      title: 'HubProxy Docs',
      description: 'Official documentation for the Docker and GitHub acceleration proxy.',
      markdown: {
        container: {
          infoLabel: 'Info',
          noteLabel: 'Note',
          tipLabel: 'Tip',
          warningLabel: 'Warning',
          dangerLabel: 'Danger',
          detailsLabel: 'Details',
          importantLabel: 'Important',
          cautionLabel: 'Caution',
        },
        codeCopyButton: {
          tooltipText: 'Copy code',
          copiedText: 'Copied',
        },
      },
      themeConfig: {
        logoLink: '/en/',
        nav: [
          { text: 'Guides', link: '/en/guides/docker-mirror/', activeMatch: '/en/guides/' },
          { text: 'Deployment', link: '/en/deployment/architecture/', activeMatch: '/en/deployment/' },
          { text: 'Configuration', link: '/en/configuration/reference/', activeMatch: '/en/configuration/' },
          { text: 'FAQ', link: '/en/faq/' },
        ],
        sidebar: [
          { text: 'Introduction', link: '/en/' },
          {
            text: 'Getting Started',
            collapsed: false,
            items: [
              { text: 'Quick Start', link: '/en/getting-started/quick-start/' },
              { text: 'System Installation', link: '/en/getting-started/install/' },
            ],
          },
          {
            text: 'Deployment',
            collapsed: true,
            items: [
              { text: 'Recommended Architecture', link: '/en/deployment/architecture/' },
              { text: 'Docker Deployment', link: '/en/deployment/docker/' },
              { text: 'Reverse Proxy', link: '/en/deployment/reverse-proxy/' },
            ],
          },
          {
            text: 'Guides',
            collapsed: true,
            items: [
              { text: 'Docker Mirror', link: '/en/guides/docker-mirror/' },
              { text: 'Registry Sources', link: '/en/guides/docker-mirror-sources/' },
              { text: 'GitHub Acceleration', link: '/en/guides/github-proxy/' },
              { text: 'Hugging Face Acceleration', link: '/en/guides/huggingface/' },
              { text: 'Kubernetes & containerd', link: '/en/guides/kubernetes-containerd/' },
              { text: 'NAS Configuration', link: '/en/guides/nas/' },
              { text: 'Offline Images', link: '/en/guides/offline-images/' },
              { text: 'Transfer Capabilities', link: '/en/guides/capabilities/' },
              { text: 'Development & Build', link: '/en/guides/development/' },
            ],
          },
          {
            text: 'Configuration',
            collapsed: true,
            items: [
              { text: 'config.toml Reference', link: '/en/configuration/reference/' },
              { text: 'Environment Variables', link: '/en/configuration/environment/' },
            ],
          },
          {
            text: 'Security',
            collapsed: true,
            items: [
              { text: 'Security Overview', link: '/en/security/overview/' },
              { text: 'IP Trust', link: '/en/security/ip-trust/' },
            ],
          },
          { text: 'FAQ', link: '/en/faq/' },
        ],
        outline: { level: [2, 3], label: 'On this page' },
        docFooter: { prev: 'Previous page', next: 'Next page' },
        editLink: {
          pattern: 'https://github.com/sky22333/hubproxy/edit/main/docs/:path',
          text: 'Edit this page on GitHub',
        },
        search: {
          provider: 'local',
          options: {
            detailedView: true,
            translations: {
              button: { buttonText: 'Search docs', buttonAriaLabel: 'Search docs' },
              modal: {
                displayDetails: 'Display detailed list',
                resetButtonTitle: 'Reset search',
                backButtonTitle: 'Back',
                noResultsText: 'No results found',
                footer: {
                  selectText: 'to select',
                  selectKeyAriaLabel: 'Enter',
                  navigateText: 'to navigate',
                  navigateUpKeyAriaLabel: 'Up',
                  navigateDownKeyAriaLabel: 'Down',
                  closeText: 'to close',
                  closeKeyAriaLabel: 'Escape',
                },
              },
            },
          },
        },
        darkModeSwitchLabel: 'Appearance',
        lightModeSwitchTitle: 'Switch to light theme',
        darkModeSwitchTitle: 'Switch to dark theme',
        sidebarMenuLabel: 'Menu',
        returnToTopLabel: 'Return to top',
        langMenuLabel: 'Change language',
        skipToContentLabel: 'Skip to content',
        footer: {
          message: 'Released under the MIT License',
          copyright: 'Copyright © HubProxy',
        },
      },
    },
  },
})
