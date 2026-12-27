# Контракт событий

> **Создавайте этот файл только когда** фича продюсит или консьюмит события (новый тип события, изменённая форма payload, новое предположение о delivery/ordering/retry, breaking consumer-visible изменение). Если event contract не нужен — не создавайте файл.

## Scope

- Связанные `AC-*`: `AC-001`
- Связанные `DEC-*`: `DEC-001`

## EVT-001 Event 1

- Продюсер:
- Консьюмер:
- Назначение:
- Trigger:
- Payload:
  - `field_name` - тип или shape, смысл
- Delivery Expectation:
- Ordering / Retry Assumptions:
- Обработка ошибок:
- Связанные `AC-*`:

## EVT-002 Event 2 — same structure (Producer / Consumer / Purpose / Trigger / Payload / Delivery / Ordering / Failure handling / Related AC)

## Notes

- Фиксируйте только те границы событий, которые существенно влияют на реализацию
