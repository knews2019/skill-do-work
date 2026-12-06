# Coordinated queue run

Continuous selection, three unfinished claims. Baseline revision 461befda.

| Request | Builder | Dispatched UTC | Hand-back | Status |
|---|---|---|---|---|
| REQ-821 | Sol | 2026-12-06T12:40:39Z | REQ-821-handback.md | Building |
| REQ-822 | Astra | 2026-12-06T12:40:39Z | REQ-822-handback.md | Building |
| REQ-823 | Gemini Neon | 2026-12-06T12:40:39Z | REQ-823-handback.md | Building |

Continuation: `do-work-cli --format json advance --continuous --active-ceiling 3 --run-member REQ-821 --run-member REQ-822 --run-member REQ-823 --run-member REQ-824 --run-member REQ-826 --run-member REQ-827 --run-member REQ-828`
