# speckeep Docs

> **Current docs: speckeep 2.0.** Looking for [1.x documentation](/v1/en/)?

`speckeep` is a lightweight project context kit for development agents and humans.

This documentation is organized into a few practical guides:

- [Overview](overview.md)
- [Proof Cards](positioning.md)
- [CLI Reference](cli.md)
- [Workflow Model](workflow.md)
- [Architecture](architecture.md)
- [Agents](agents.md)
- [Language and Configuration](language-and-config.md)
- [Self-Hosting and Development](self-hosting.md)
- [Examples & Recipes](examples.md) — full lifecycle walkthrough plus recipes for package, audit, navigation, grill, constitution, CI guard, import/upgrade, and demo
- [FAQ](faq.md)
- [Glossary](glossary.md)
- [Roadmap](roadmap.md)

Built with **Go 1.26+**.

## Quick Start

```bash
# npm is the recommended install path (current release: v2.0.0)
npm install -g speckeep@2.0.0

speckeep init my-project --lang en --agents claude --agents codex
```

This creates:

- `.speckeep/` workspace files
- project-local agent command files when `--agents` is used
- `AGENTS.md` guidance linked to speckeep structure, workflow, and templates

For a concise product summary, see the root [README](https://github.com/bzdvdn/speckeep/blob/master/README.md) and [MVP](https://github.com/bzdvdn/speckeep/blob/master/MVP.md).
