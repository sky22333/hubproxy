---
layout: home
title: HubProxy 文档
description: Docker 与 GitHub 加速代理服务的官方文档，涵盖部署、配置与安全实践。
hero:
  name: HubProxy
  text: 轻量级自托管加速代理
  tagline: Docker 镜像加速、GitHub / Hugging Face 文件加速、离线镜像打包与镜像搜索，单二进制部署。
  image:
    src: /hero.svg
    alt: HubProxy
  actions:
    - theme: brand
      text: 快速开始
      link: /getting-started/quick-start/
    - theme: alt
      text: GitHub
      link: https://github.com/sky22333/hubproxy
features:
  - icon: 🐳
    title: Docker 镜像加速
    details: 兼容 Docker Registry API v2，支持 Docker Hub、GHCR、Quay、GCR、registry.k8s.io 等仓库。
    link: /guides/docker-mirror/
    linkText: 查看指南
  - icon: ⚡
    title: GitHub 文件加速
    details: 在完整 URL 前加域名即可加速 Release、Raw、Clone、API 与 Hugging Face 下载。
    link: /guides/github-proxy/
    linkText: 查看指南
  - icon: 📦
    title: 离线镜像包
    details: 在线打包镜像为 tar，支持单镜像与批量下载，一次性令牌防滥用。
    link: /guides/offline-images/
    linkText: 查看指南
  - icon: 🔎
    title: 镜像搜索
    details: 内置 Docker Hub 镜像搜索与标签浏览，支持架构与标签信息查看。
  - icon: 🛡️
    title: 智能限流
    details: 按真实客户端 IP 限流，支持黑白名单与仓库访问控制。
    link: /security/overview/
    linkText: 安全实践
  - icon: 🧱
    title: 完全自托管
    details: 单二进制部署，不依赖第三方免费 CDN 代理服务。
    link: /deployment/architecture/
    linkText: 部署架构
---

## 推荐文档

- 公网部署请优先阅读 [推荐部署架构](/deployment/architecture/) 与 [反向代理配置](/deployment/reverse-proxy/)
- K8s / NAS 用户见 [Kubernetes 与 containerd](/guides/kubernetes-containerd/)、[NAS 配置](/guides/nas/)
- 能力边界见 [传输特性](/guides/capabilities/)，扩展开发见 [二次开发与构建](/guides/development/)
- 配置项说明见 [config.toml 参考](/configuration/reference/)
