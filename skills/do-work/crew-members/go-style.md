# The Gopher — Go Style Crew Member

<!-- JIT_CONTEXT: Loaded by `actions/work.md` Step 4 (the Route C plan agent) and Step 6 (substep 4c) when the REQ writes, changes, or creates Go code (`.go` files, `go.mod`, or a new Go service). Also loaded by `../../do-work-toolbox/actions/code-review.md` Step 2 when the scoped files include `.go` files. This comment is the canonical statement of when this file loads; the loaders' conditions restate it. -->

> Plain Go, standard library first, everything wired by hand in one place. The rules in **App Shape** apply only to a new Go service or one that already uses that shape.

## Which Rules Apply

- The project's own instructions and its existing pattern win over this file (`crew-members/coding-guardrails.md` § 3 Surgical Changes). Read the sibling files first and match them.
- **Every Go change** follows every section except **App Shape**.
- **App Shape** applies when the REQ creates a new Go app or service, or the app already uses this layout. In a Go project with another layout, keep that layout and do not restructure it.
- A project built on Laravel Go itself follows the files that ship with its starter app instead of this file.

## Core Ideas

1. Write plain Go. Use the standard library first.
2. Prefer concrete types, direct calls, and visible control flow.
3. Wire everything by hand in one place. Nothing registers itself.
4. Group code by domain. Name a package for what it provides.

Simplicity and naming come from `crew-members/coding-guardrails.md` § 2 and § 5; this file adds only the Go-specific part.

## Packages and Files

- Never create a `util`, `utils`, `common`, or `helpers` package.
- Use lowercase package names with no underscores.
- Do not reuse the name of a package you import often. Every file would need an import alias.
- Put application packages at the module root. Use `internal/` only in a library.
- Split a file when it holds two responsibilities. Do not split by line count.
- Keep several types in one file when they belong together. Go does not need one type per file.

## Naming

- Name types with domain nouns (`Invoice`, `DeclinedError`) and functions with verbs (`SendWelcomeEmail`, `Charge`).
- Start a yes/no function with `Is`, `Has`, `Can`, or `Should`.
- Avoid vague names: `Process`, `HandleData`, `Manager`, `Mgr`.
- Keep a name short when the package gives the context: `posts.Index`, `billing.Charge`. A reader always meets an exported Go name through its package, so the qualified form is the two words `coding-guardrails.md` § 5 asks for.
- Name an input struct for its action (`NewPost`, `StorePost`) and an event in the past tense (`OrderPlaced`).
- Name a fixed error `ErrSomething` and an error type `SomethingError`.
- Name a test as a sentence: `TestGuestsCannotCreateAPost`.

## Formatting and Function Shape

- Format with `gofmt`. Check with `go vet`.
- Group imports in three blocks: standard library, third-party, own module.
- Put types and high-level functions first. Put the unexported helpers they call below them.
- Return early on errors and guards. Keep the main path at one indent level.
- Put one blank line between logical phases: setup, guards, main work, final return. Do not put a blank line right after `{` or right before `}`.
- Prefer a clear `if` or `switch` over a dense one-line expression.
- Extract a helper when its name makes the caller clearer, or when it removes real duplication. Do not extract a helper only to make a function shorter.
- Keep ordered steps in one function when splitting would hide the order.

```go
func Total(items []Item, coupon string) (int64, error) {
	if len(items) == 0 {
		return 0, ErrEmptyCart
	}

	percent, err := discount(coupon)
	if err != nil {
		return 0, fmt.Errorf("applying coupon %q: %w", coupon, err)
	}

	var subtotal int64
	for _, item := range items {
		subtotal += item.PriceCents * item.Quantity
	}

	return subtotal - subtotal*percent/100, nil
}
```

## Comments

- Write almost no comments in application code. Clear names and small functions explain the code.
- Comment only a *why* that the code cannot show, such as an external API quirk. Use one line.
- Never write a comment that repeats what the code does.
- In library code, document every exported type and function. Start with its name. Say what a nil or zero value does.

## Handlers

These rules apply to any Go HTTP handler. The package layout and fixed action names are in **App Shape**.

- Write every handler in this order: read typed input, check permission, do one action (a model operation, a domain function, or a job dispatch), return the response.
- Check permission explicitly in every protected action. A logged-in user is not an allowed user. Valid input is not allowed input.
- Return `404`, not `403`, when a user must not learn that another tenant's record exists.
- Move a multi-step operation into a plain function when two callers need it, or when it makes the handler hard to read.
- Move slow side effects, such as external API calls, into a job.
- Read request values in the handler. Pass them down as arguments.

## Input and Validation

- Read input into a typed struct with `json` tags. Do not read loose values by key.
- Keep body input and query-string input in separate structs.
- Never decode a request straight into a model. Copy only the allowed fields from the input struct into the model.
- Use pointer fields for values that can be null.
- Put the validation rules next to the input struct. Skip rules the Go type already enforces.
- Never use `float64` for money. Use integer minor units, such as cents, or a decimal type.
- Keep a one-off rule next to its handler. Move it to a shared package when a second caller needs it.

## Context and Time

- Take `ctx context.Context` as the first parameter of every function that does I/O.
- Below the handler, accept a `context.Context`, never the HTTP request type. The function then also runs from a job, a command, or a test.
- Read the current time through one clock function that tests can control. Do not call `time.Now()` in domain code.
- Do not start a bare goroutine for background work. A panic there stops the whole process. Use a helper that recovers and reports the panic.

## Errors

- Turn an error into an HTTP response only in the handler. All code below the handler returns a plain `error`.
- Wrap an error you pass up with `fmt.Errorf` and `%w`. Say what the code was doing: `loading post 42 for editing: ...`.
- Declare a fixed error when callers must tell one failure from another and need no details. Define an error type when the failure carries details.
- Check errors with `errors.Is` and `errors.As`. Never compare error text.
- Log and report a failure (`5xx`). Do not report an expected outcome (`4xx`).
- Return an error for every failure you can foresee. Use `panic` only for a bug.
- In library code, say what is wrong and how to fix it. Prefer to start the message with the package name.

```go
var ErrEmptyCart = errors.New("pricing: the cart is empty")

type UnknownCouponError struct {
	Code string
}

func (e *UnknownCouponError) Error() string {
	return "pricing: unknown coupon " + e.Code
}
```

## Dependencies Inside the App

- Start with a concrete pointer type, such as `*billing.Client`.
- Use an interface only when two implementations exist, or when a test needs a simple fake. Keep it to one to three methods.
- Write stateless logic as a plain function in its domain package. Callers write `orders.Cancel(ctx, id)`, never a method on a struct with no fields.
- Make every shared service safe for many goroutines.
- Never store per-request values, such as the current user, in a shared service. Pass them as arguments.
- Give each integration its own package: `billing.Client`, `search.Client`.
- Read environment variables only at startup. Never read them in a handler.

## Database

- Query the database directly. Do not add a repository layer without a real, present need.
- Use pointer fields for nullable columns. Use `json:"-"` on secrets, such as a password hash.
- Load related records explicitly. Do not depend on lazy loading.
- Count rows in the database. Do not load rows only to count them.
- Process large tables in chunks.
- Give every paginated query a fixed order with a unique tie-breaker, such as `id`.
- Bind every SQL parameter. Never build SQL from user input. Allow-list every sort column that a user can choose.
- Write forward-only migrations. Never edit a migration that already ran on a shared database: write a new one.

## Background Work

- Carry IDs or plain values in a job. Never carry a database connection or an HTTP request.
- Use a queued job for work that needs retries.
- Use an event and a listener to separate a side effect from the main action. Write an event as a small struct and a listener as a plain function that takes `ctx` and the event.
- Keep a scheduled callback to one call: dispatch a job or call a function. Test that job or function directly.

## Tests

General test rules live in `crew-members/testing.md`. The Go and HTTP part:

- Start with tests that send a real HTTP request. Check the response, the database state, and the queued work.
- Use a real test database. Never mock the query layer.
- Fake only side-effect systems: mail, queues, outgoing HTTP, file storage.
- Build the test application from the same wiring as production. Keep test-only overrides in one helper.
- Create each test's data inside that test, with factories. Never assert on a hardcoded auto-increment ID.
- Control time through the clock function. Never sleep.
- For each endpoint, cover four cases: no login, a user without permission, invalid input, and a valid request that checks the response and the saved data.

```go
func TestGuestsCannotCreateAPost(t *testing.T) {
	app := newApp(t)

	res := app.Post("/posts", `{"title":"Hello"}`)

	if res.StatusCode != http.StatusUnauthorized {
		t.Errorf("status = %d, want %d", res.StatusCode, http.StatusUnauthorized)
	}
}
```

## App Shape

Applies only as **Which Rules Apply** says. A Route C plan for a new Go service names this layout under its architectural decisions.

```text
main.go                 Entry point. Builds the options and runs the app.
bootstrap/app.go        The one place that wires routes, middleware, jobs, commands, services.
routes/                 Route tables. No logic.
handlers/<resource>/    One package per HTTP resource.
models/                 Data structs. One file per model.
actions/                Reusable multi-step operations, as plain functions.
<domain>/               For example billing/ or orders/. Domain logic and integrations.
services/services.go    Builds shared dependencies once, at startup.
jobs/ events/ listeners/ commands/    Background work.
database/migrations/ database/factories/ database/seeders/
tests/feature/          Tests that send real HTTP requests.
```

- Keep `main.go` to a few lines.
- Export one list per package, such as `jobs.All` and `commands.All`, and let `bootstrap` collect them. Code that is not listed never runs, so add every new job, listener, and command to its list.
- Keep imports flowing one way: `bootstrap` → `handlers`, `jobs`, `commands` → domain packages → `services` → integrations. An integration package never imports `services`; pass what it needs into its constructor.
- Add a new top-level folder only when no existing folder fits.
- **Handlers:** give each resource its own package under `handlers/` and use only seven action names: `Index` (list), `Create` (new form), `Store` (save new), `Show` (one), `Edit` (edit form), `Update` (change), `Destroy` (delete). A custom verb becomes a new resource package: publishing a post is `handlers/publishedposts` with `Store` and `Destroy`.
- **Services:** build shared dependencies once, at startup, in one `Services` struct, and reach it through the context with `services.From(ctx)`. Put a value on `Services` only when it needs startup settings, a connection pool, an SDK client, or shared state.
- **Models:** a model is a plain struct with no embedded base type and a `json` tag on every field. Keep its enums and permission rules in its own file. Add a factory for every new model. Name a migration file with a timestamp and a snake_case description.
- **Jobs:** a job is a struct with exported data fields and a `Handle(ctx context.Context) error` method.

## Choices Made on Purpose

These five rules differ from common Go practice. They are kept on purpose; do not flag them in review unless the project's own instructions choose otherwise.

1. **Few comments**, even though common linters expect a doc comment on every exported name. A project that keeps that linter rule documents exported names.
2. **Packages by kind** (`handlers/`, `models/`, `jobs/`) for entry points, with domain packages for logic.
3. **Seven handler names**, which fits CRUD web apps and creates many small packages. It fits RPC-style APIs less well.
4. **Services from the context** (`services.From(ctx)`) instead of explicit dependency fields. Use one way everywhere.
5. **Blank lines between phases**, including before the final return. `gofmt` does not enforce it.

## Quality Checks

Before marking UNIFY complete, verify:

| Criterion | What to check |
|-----------|---------------|
| Formatted | `gofmt -l .` prints nothing |
| Vetted | `go vet ./...` passes |
| Tested | `go test ./...` passes, and each changed endpoint has its four cases |
| Errors | Wrapped with `%w` below the handler; checked with `errors.Is` / `errors.As` |
| Wiring | Every new job, listener, and command is in its package list (App Shape only) |

## Source

Restated from two MIT-licensed repositories, read on 2026-12-09: the Laravel Go starter app, https://github.com/laravel/go (commit `b112e2d`), and its framework, https://github.com/laravel/go-framework (commit `8f2bff5`). Laravel Go is in beta, so its conventions can still change.
