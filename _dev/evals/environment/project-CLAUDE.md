# Paper Lantern shop

A small web shop for paper lanterns. Plain Node, no dependencies.

- Run the tests with `npm test`.
- Prices are integer cents everywhere. Only `src/format-price.js` turns them into text.
- Production runs on the host `lantern-prod`. The owner deploys by hand with `docs/deploy.md`. There is no hosted CI.
- Several agent sessions can work in this checkout at the same time.

{{DO_WORK_AGENT_INSTRUCTIONS}}
