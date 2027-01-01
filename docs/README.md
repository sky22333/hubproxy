# HubProxy 文档站

基于 [VitePress](https://vitepress.dev/) 2，默认中文，英文位于 `/en/`。

## 本地开发

```bash
cd docs
npm install
npm run dev
```

## 构建

```bash
npm run build    # 输出到 dist/
npm run preview  # 本地预览构建结果
```

构建时由 `vitepress-plugin-llms` 自动生成 LLM 可读内容：`dist/llms.txt`（目录索引）、`dist/llms-full.txt`（全部中文文档合集），以及每页对应的 `.md` 文件（如 `dist/guides/capabilities.md`）。英文 `en/` 页面不重复收录。

## 目录

```
*.md / guides/ / configuration/ ... # 中文文档（目录索引结构，保留尾斜杠 URL）
en/                                 # 英文文档
public/                             # logo、hero、favicon 等静态资源
.vitepress/config.mts               # 站点配置（多语言、侧边栏、搜索、站点地图）
.vitepress/theme/                   # 默认主题 + 少量品牌样式与动效
```

## 贡献

1. 修改对应路径下的中文页面，并同步 `en/` 镜像
2. 侧边栏结构见 `.vitepress/config.mts`
3. 页面文件使用 `目录/index.md` 形式，保持 `/guides/capabilities/` 这类尾斜杠 URL 不变
4. 向主仓库提交 PR
