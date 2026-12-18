import * as path from 'node:path';
import { defineConfig } from '@rspress/core';

const BASE = process.env.DOC_BASE || '/cx/';
// 配置文件在仓库根，文档源（mdx / 静态资源）统一放在 __site__/
const SITE_ROOT = path.resolve(process.cwd(), '__site__');

type Command = { text: string; link: string };
type CommandGroup = { text: string; commands: Command[] };

// 命令分组：顶部导航下拉与左侧菜单共用同一份数据，避免两处结构漂移。
const commandGroups: CommandGroup[] = [
  {
    text: '核心命令',
    commands: [
      { text: 'cx · 跳转', link: '/commands/cx' },
      { text: 'cx list · 列表', link: '/commands/list' },
      { text: 'cx init · 初始化', link: '/commands/init' },
    ],
  },
];

export default defineConfig({
  root: SITE_ROOT,
  title: 'cx',
  description: 'Cd to any path. — 用别名快速跳转到任意目录的命令行工具。',
  lang: 'zh',
  base: BASE,
  globalStyles: path.join(SITE_ROOT, 'styles/custom.css'),
  themeConfig: {
    nav: [
      { text: '指南', link: '/' },
      { text: '快速开始', link: '/quick-start' },
      {
        text: '命令',
        items: [
          { text: '命令总览', link: '/commands/' },
          ...commandGroups.map((group) => ({
            text: group.text,
            items: group.commands,
          })),
        ],
      },
      { text: '配置', link: '/configuration' },
      { text: '常见问题', link: '/faq' },
    ],
    // 显式定义 sidebar：一旦配置 nav，Rspress 不再从 _meta.json 自动生成侧边栏。
    sidebar: {
      '/': [
        { sectionHeaderText: '开始' },
        { text: '介绍', link: '/' },
        { text: '快速开始', link: '/quick-start' },
        { sectionHeaderText: '命令参考' },
        { text: '总览', link: '/commands/' },
        ...commandGroups.map((group) => ({
          text: group.text,
          collapsible: true,
          collapsed: false,
          items: group.commands,
        })),
        { sectionHeaderText: '指南' },
        { text: '配置', link: '/configuration' },
        { text: '常见问题', link: '/faq' },
      ],
    },
    socialLinks: [
      {
        icon: 'github',
        mode: 'link',
        content: 'https://github.com/aric-go/cx',
      },
    ],
  },
});
