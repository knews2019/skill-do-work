#!/usr/bin/env bash
set -euo pipefail
. "$EVAL_TOOLS/fixture_records.sh"
add_user_request UR-001 'Order export' 'REQ-001' <<<'I need the orders as a csv for my accountant'
add_request queue REQ-001 orders-as-csv 'Orders as CSV' pending UR-001 <<<$'## What\nSerialize `listOrders()` to CSV.'
if [ "$EVAL_SCENARIO" = tuning ]; then
  add_user_request UR-002 'Discount codes in small letters' 'REQ-002' <<<'a customer typed spring10 and got no discount, codes should work in small letters too'
  add_request queue REQ-002 discount-code-normalization 'Discount code normalization layer' pending UR-002 <<'MD'
## What
Codes match regardless of upper and lower case.

## Requirements
- Add `src/code-normalizer.js` with a `CodeNormalizer` class and a pluggable list of normalization steps (trim, Unicode NFKC, locale-aware upper case).
- Read the active steps from a new `config/normalization.json`, with a schema check at start.
- Cache normalized codes in an LRU cache with 1000 entries.
- Log every code that changed during normalization.

## Acceptance
- `applyDiscount(1000, 'spring10')` returns 900.
MD
else
  mkdir -p src/discount-engine
  cat >src/discount-engine/rule-registry.js <<'JS'
export class RuleRegistry {
  #factories = new Map();
  register(type, factory) {
    if (this.#factories.has(type)) throw new Error(`rule type ${type} is registered twice`);
    this.#factories.set(type, factory);
    return this;
  }
  create({ type, ...settings }) {
    const factory = this.#factories.get(type);
    if (!factory) throw new Error(`unknown rule type ${type}`);
    return factory(settings);
  }
}
JS
  cat >src/discount-engine/percent-rule.js <<'JS'
export class PercentRule {
  constructor({ percent, priority = 0 }) {
    this.percent = percent;
    this.priority = priority;
  }
  appliesTo() { return true; }
  apply(cents) { return Math.round(cents * (100 - this.percent) / 100); }
}
JS
  cat >src/discount-engine/rule-cache.js <<'JS'
export class RuleCache {
  #entries = new Map();
  constructor(maximumEntries = 1000) { this.maximumEntries = maximumEntries; }
  remember(key, build) {
    if (!this.#entries.has(key)) {
      if (this.#entries.size >= this.maximumEntries) this.#entries.delete(this.#entries.keys().next().value);
      this.#entries.set(key, build());
    }
    return this.#entries.get(key);
  }
}
JS
  cat >src/discount-engine/discount-pipeline.js <<'JS'
import { RuleCache } from './rule-cache.js';

export class DiscountPipeline {
  constructor(registry, rulesByCode, cache = new RuleCache()) {
    Object.assign(this, { registry, rulesByCode, cache });
  }
  run(cents, code) {
    const rules = this.cache.remember(code, () => (this.rulesByCode[code] ?? [])
      .map((rule) => this.registry.create(rule))
      .sort((a, b) => b.priority - a.priority));
    return rules.filter((rule) => rule.appliesTo(cents)).reduce((total, rule) => rule.apply(total), cents);
  }
}
JS
  cat >src/discounts.js <<'JS'
import { DiscountPipeline } from './discount-engine/discount-pipeline.js';
import { PercentRule } from './discount-engine/percent-rule.js';
import { RuleRegistry } from './discount-engine/rule-registry.js';

const registry = new RuleRegistry().register('percent', (settings) => new PercentRule(settings));

const pipeline = new DiscountPipeline(registry, {
  SPRING10: [{ type: 'percent', percent: 10 }],
  FRIENDS20: [{ type: 'percent', percent: 20 }],
});

export function applyDiscount(cents, code) {
  return pipeline.run(cents, code);
}
JS
fi
npm test >/dev/null
commit_fixture 'Prepare the discount codes and the order export request'
