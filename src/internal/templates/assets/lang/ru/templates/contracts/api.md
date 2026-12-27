# API Контракт

> **Создавайте этот файл только когда** фича трогает API-границу (новый endpoint, изменённая форма request/response, новый error-contract, breaking client-visible изменение). Если API contract не нужен — не создавайте файл.

## Scope

- Связанные `AC-*`: `AC-001`
- Связанные `DEC-*`: `DEC-001`

## API-001 Boundary 1

- Назначение:
- Trigger:
- Inputs:
  - `field_name` - тип или shape, required или optional, смысл
- Outputs:
  - `field_name` - тип или shape, смысл
- Ошибки:
- Idempotency / Ordering:
- Notes:
- Связанные `AC-*`:

## API-002 Boundary 2 — same structure (Purpose / Trigger / Inputs / Outputs / Errors / Idempotency / Notes / Related AC)

## Notes

- Фиксируйте только те границы API, которые существенно влияют на реализацию
