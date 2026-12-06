# Coordinated queue run

Continuous selection, three unfinished claims. Baseline revision 461befda.

| Request | Builder | Dispatched UTC | Hand-back | Status |
|---|---|---|---|---|
| REQ-821 | Sol | 2026-12-06T12:40:39Z | REQ-821-handback.md | Built at 619abf4b, reclaimed after repair |
| REQ-822 | Astra | 2026-12-06T12:40:39Z | REQ-822-handback.md | Built at d32a2c1b, waiting for repair |
| REQ-823 | Gemini Neon | 2026-12-06T12:40:39Z | REQ-823-handback.md | Integrating fa43aa34 |
| REQ-829 | Sol | 2026-12-06T12:43:49Z | REQ-829-handback.md | Finalized 8ea6cf99, v0.335.54, 2 full green gates, 0 restarts |

Both baseline runs at 461befda exited 1. The board test found 22 instead of 25 entries completed on 2026-08-15 after archive retirement.

Continuation: `do-work-cli --format json advance --continuous --active-ceiling 3 --run-member REQ-821 --run-member REQ-822 --run-member REQ-823 --run-member REQ-824 --run-member REQ-826 --run-member REQ-827 --run-member REQ-828 --run-member REQ-829`
