# <Название задачи>

Status: in-progress
Mode: card
Context: .speckeep/constitution.summary.md, REPOSITORY_MAP.md, <module>/module-context/context.md
Baseline: <commit sha or worktree:<digest> from speckeep baseline>

## Цель
<1–2 строки: кто получает пользу и что меняется.>
Out: <одна строка: что эта задача осознанно не делает.>

## Критерии приемки
- AC-001 Given <начальное состояние> When <действие> Then <наблюдаемый результат>.
- AC-002 ...

## Границы
- In: <модуль/пути>
- Out: <что не входит>

## Задачи
- [ ] T1.1 <маленький проверяемый шаг> — Touches: <path>
- [ ] T1.2 <маленький проверяемый шаг> — Touches: <path>
- [ ] T1.3 <проверка поведения> — Touches: <test path>
      Proof: test <test path> <test name>

## Покрытие критериев приемки
- AC-001 -> T1.1, T1.3
