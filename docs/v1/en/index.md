> **Version 1.x (legacy).** These are the docs for speckeep 1.x. For the current 2.0 docs, see [English 2.x](/en/) or [Russian 2.x](/ru/).

# speckeep Docs

`speckeep` is a lightweight project context kit for development agents and humans.

This documentation is organized into a few practical guides:

- [Overview](overview.md)
- [CLI Reference](cli.md)
- [Workflow Model](workflow.md)
- [Architecture](architecture.md)
- [Agents](agents.md)
- [Language and Configuration](language-and-config.md)
- [Self-Hosting and Development](self-hosting.md)
- [Examples & Recipes](examples.md) — full lifecycle walkthrough plus a recipe for every secondary command (propose, grill, research, diagnose, converge, challenge, scope, glossary, hotfix, handoff, recap, rollback, repo-map, import, guard, self-update, express lane)
- [FAQ](faq.md)
- [Glossary](glossary.md)
- [Roadmap](roadmap.md)

Built with **Go 1.26+**.

## Quick Start

```bash
# npm is the recommended install path (current release: v1.4.1)
npm install -g speckeep@1.4.1

speckeep init my-project --lang en --agents claude --agents codex
```

This creates:

- `.speckeep/` workspace files
- project-local agent command files when `--agents` is used
- `AGENTS.md` guidance linked to SpecKeep structure, workflow, and templates

For a concise product summary, see the root [README](https://github.com/bzdvdn/speckeep/blob/master/README.md) and [MVP](https://github.com/bzdvdn/speckeep/blob/master/MVP.md).
