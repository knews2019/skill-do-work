Reviewer: gpt-6.3-astra, effort medium. VERDICT: APPROVE. BLOCKING: none.
NOT BLOCKING: `internal/publication/answer_test.go:257` looks for `status: pending` as a part of the text, so `status: pending-answers` would match too. A check of the whole status line protects the second-answer case better.
All requirements met. The reviewer put the original `answer.go` back in a temporary copy: the requested regression row failed there and passes with the fix. A separate temporary test with two answers in a row and exact status lines passed too. RISK: Low. ACCEPTANCE: Pass.
