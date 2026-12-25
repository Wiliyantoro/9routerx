# 9RouterX

**9RouterX is a self-hosted LLM gateway and token saver in a single Go binary that routes Claude Code, Cursor and Codex across hundreds of providers with automatic failover.**

This npm package installs the native `9routerx` binary for your platform (Windows, macOS Intel/Apple Silicon, Linux x64/ARM64). The `9routerx` command from npm is a Node.js launcher (`bin/launcher.js`) and needs Node.js **>= 18**. The gateway it starts is a Go executable and does not need Node.js after that.

- Website: [https://9routerx.yanstd.dev](https://9routerx.yanstd.dev)
- Installation guide: [https://9routerx.yanstd.dev/installation.html](https://9routerx.yanstd.dev/installation.html)
- Docker deployment: [https://9routerx.yanstd.dev/deploy-docker.html](https://9routerx.yanstd.dev/deploy-docker.html)
- Source: [https://github.com/yanstd888/9routerx](https://github.com/yanstd888/9routerx)
- Author: [https://yanstd.dev](https://yanstd.dev)

## Install

```bash
npm install -g 9routerx
```

Requires Node.js **>= 18**. Other install methods (script installer, release binaries, Docker, source builds) are covered in the [installation guide](https://9routerx.yanstd.dev/installation.html).

## Quick start

**1. Start** the gateway with `9routerx` and open [http://127.0.0.1:20128](http://127.0.0.1:20128). The first **local** login uses `123456` unless you set `INITIAL_PASSWORD`; change it in **Settings → Profile**. A remote login with the default password is refused until it is changed.

**2. Create a client key** in **Settings → API Keys → Create Key**. With zero keys configured, every API request returns `401`.

**3. Send a request.** `oc/big-pickle` from OpenCode Free needs no upstream login:

```bash
curl http://127.0.0.1:20128/v1/chat/completions \
  -H "Authorization: Bearer sk-YOUR-KEY" \
  -H "Content-Type: application/json" \
  -d '{"model":"oc/big-pickle","messages":[{"role":"user","content":"hello"}]}'
```

Point Claude Code, Cursor, Codex, Cline and other OpenAI- or Anthropic-compatible clients at `http://127.0.0.1:20128/v1`. Per-tool settings: [client setup](https://9routerx.yanstd.dev/client-setup.html).

## What you get

- One local endpoint for OpenAI Chat Completions, Anthropic Messages, the Responses API, embeddings, model catalogs and Ollama-compatible chat
- Automatic failover across subscription, cheap API and free/keyless providers
- Token Saver compression for verbose tool output
- Per-key daily USD ceilings, rate limits, CIDR allowlists and scoped endpoint permissions
- Embedded Svelte dashboard and SQLite database — no Node.js, Python, PostgreSQL or Redis at runtime

## Docker

For a published container port, set `HOST=0.0.0.0` (the default loopback listener is not reachable through `-p`):

```bash
docker run -d --name 9routerx --restart unless-stopped \
  -p 20128:20128 -v 9router-data:/data \
  -e PORT=20128 -e DATA_DIR=/data -e HOST=0.0.0.0 \
  -e INITIAL_PASSWORD=your-secure-password \
  ghcr.io/yanstd888/9routerx:latest
```

Full container notes: [https://9routerx.yanstd.dev/deploy-docker.html](https://9routerx.yanstd.dev/deploy-docker.html).

## Documentation

| Topic | Link |
| :--- | :--- |
| Product site and docs | [https://9routerx.yanstd.dev](https://9routerx.yanstd.dev) |
| Installation | [https://9routerx.yanstd.dev/installation.html](https://9routerx.yanstd.dev/installation.html) |
| Docker | [https://9routerx.yanstd.dev/deploy-docker.html](https://9routerx.yanstd.dev/deploy-docker.html) |
| Client setup | [https://9routerx.yanstd.dev/client-setup.html](https://9routerx.yanstd.dev/client-setup.html) |
| GitHub repository | [https://github.com/yanstd888/9routerx](https://github.com/yanstd888/9routerx) |
| Releases | [https://github.com/yanstd888/9routerx/releases](https://github.com/yanstd888/9routerx/releases) |
| Author | [https://yanstd.dev](https://yanstd.dev) |

## License

MIT. See the [license on GitHub](https://github.com/yanstd888/9routerx/blob/main/LICENSE).

9RouterX is an independent project, not affiliated with 9Router, OpenRouter, LiteLLM or OmniRoute. You are responsible for each provider's terms of service.
