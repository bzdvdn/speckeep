# Quick SpecKeep 2.0 terminal demo

Output demo/speckeep-demo.gif

Require bash
Require git
Require sed

Set Shell "bash"
Set Theme "Catppuccin Mocha"
Set FontSize 28
Set Width 1200
Set Height 720
Set Padding 20
Set TypingSpeed 40ms

# Clean demo workspace
Type "rm -rf demo/_work && mkdir -p demo/_work && cd demo/_work" Enter
Sleep 700ms

# Create the 2.0 demo: one task card + repository map + module context
Type "../../bin/speckeep demo . --agents claude" Enter
Sleep 1500ms

Type "ls" Enter
Sleep 500ms

Type "ls .claude/skills" Enter
Sleep 500ms

Type "sed -n '1,80p' specs/active/export-report/task.md" Enter
Sleep 1200ms

# Explore the card through the deterministic CLI
Type "../../bin/speckeep check export-report ." Enter
Sleep 900ms

Type "../../bin/speckeep trace export-report ." Enter
Sleep 900ms

Type "../../bin/speckeep doctor ." Enter
Sleep 900ms

Sleep 2s
