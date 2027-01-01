---
layout: home
title: HubProxy Docs
description: Official documentation for the Docker and GitHub acceleration proxy.
hero:
  name: HubProxy
  text: Lightweight self-hosted acceleration proxy
  tagline: Docker image acceleration, GitHub / Hugging Face file proxy, offline image archives, and image search in a single binary.
  image:
    src: /hero.svg
    alt: HubProxy
  actions:
    - theme: brand
      text: Quick Start
      link: /en/getting-started/quick-start/
    - theme: alt
      text: GitHub
      link: https://github.com/sky22333/hubproxy
features:
  - icon: 🐳
    title: Docker Mirror
    details: Docker Registry API v2 compatible, covering Docker Hub, GHCR, Quay, GCR, registry.k8s.io and more.
    link: /en/guides/docker-mirror/
    linkText: Read guide
  - icon: ⚡
    title: GitHub Acceleration
    details: Prefix any full URL with your HubProxy domain to accelerate Releases, Raw, Clone, API, and Hugging Face downloads.
    link: /en/guides/github-proxy/
    linkText: Read guide
  - icon: 📦
    title: Offline Images
    details: Package images as tar archives online, with single and batch download protected by one-time tokens.
    link: /en/guides/offline-images/
    linkText: Read guide
  - icon: 🔎
    title: Image Search
    details: Built-in Docker Hub search and tag browsing with architecture and tag details.
  - icon: 🛡️
    title: Smart Rate Limiting
    details: Rate limit by real client IP with allow/deny lists and repository access control.
    link: /en/security/overview/
    linkText: Security
  - icon: 🧱
    title: Fully Self-Hosted
    details: A single binary deployment with no dependency on free third-party CDN proxies.
    link: /en/deployment/architecture/
    linkText: Architecture
---

## Recommended Reading

- For public deployments, start with [Recommended Architecture](/en/deployment/architecture/) and [Reverse Proxy](/en/deployment/reverse-proxy/)
- K8s / NAS users: [Kubernetes & containerd](/en/guides/kubernetes-containerd/), [NAS Configuration](/en/guides/nas/)
- Capabilities and limits: [Transfer Capabilities](/en/guides/capabilities/); extension: [Development & Build](/en/guides/development/)
- Configuration reference: [config.toml Reference](/en/configuration/reference/)
