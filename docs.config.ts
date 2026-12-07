export default {
  atomDirs: [{ dir: 'catalog' }],
  homePage: './docs/home/home.tsx',
  publicDocs: ['docs/getting-started.mdx'],
  description: 'Cogo components for MyGo desktop apps, drawn on the GPU in pure Go.',
  favicons: {
    icon: `${process.env.COGO_BASE_PATH || '/'}favicon.svg`,
  },
  siteUrl: process.env.COGO_SITE_URL || 'http://localhost:3000',
  themeConfig: {
    apiHeader: {
      github: 'https://github.com/JerichoDing/cogo',
    },
    metadata: {
      openGraph: {
        image: `${process.env.COGO_BASE_PATH || '/'}og.png`,
      },
    },
    navItems: [{ href: '/getting-started', icon: 'rocket', label: 'Getting Started' }],
    prefersColor: 'auto',
    socialLinks: [{ href: 'https://github.com/JerichoDing/cogo', icon: 'github', label: 'GitHub' }],
  },
  title: 'Cogo',
};
