Purpose: Demo project for exploring SpecKeep 2.0 one-pass changes.
Non-negotiables:
- Use feature/<slug> for card/package work; hotfix/<slug> for incidents.
- Every closed task carries Proof: <kind> <path> [anchor].
- The constitution is mandatory; check/guard/archive block without it.
Stack/Architecture:
- Language-agnostic demo; detect the stack from its project manifest.
- REPOSITORY_MAP.md and module CONTEXT.md are the durable navigation layer.
Workflow/DoD:
- Ordinary bounded task: /spk-do with a do.md card.
- Package: /spk-package for multi-module, contract/data/security, or cross-service work.
- Independent audit: /spk-audit on demand.
- Close: archive by default; finish only for an explicit local merge.
Branching:
- card/package: feature/<slug>; hotfix: hotfix/<slug>.
Languages: docs=en, agent=en, comments=en
