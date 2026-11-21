# Handoff

The note passed from one session to the next. It's **rewritten at the end of every phase** (see "Ending a phase" in `CLAUDE.md`). Read it before starting work.

---

**Last finished:** project setup (not a roadmap phase). Wrote the new README and roadmap, `CLAUDE.md`, and `docs/`.

**Next:** Phase 0: Clean up what exists.

## State

- The backend builds and passes `go vet`. There are no tests yet.
- The client's `node_modules` aren't installed. Run `npm install` in `client/` before `npm run check` or `npm run dev`.
- There's no database schema in the repo, and it's unknown whether the database `POSTGRES_URL` points to still exists.

## Open items / manual steps

- `backend/.env` is tracked in git and contains a real-looking `POSTGRES_URL` and `SECRET_KEY`. The repo is private, so the decision is: untrack it, add `.env.example`, change the secrets, and **don't** rewrite history. Changing the database password may need the user to act, depending on where that database runs. Ask them.
- `psql` isn't installed. Docker is available, so plan a Docker Compose Postgres for local development.

## Notes for Phase 0

- Known backend issues to fix are listed in the Phase 0 section of `README.md` and under "Known issues" in `docs/architecture.md`.
- Dependencies are from January 2025 and the local Go toolchain is much newer. Updating them is fine, but keep the stack (see `docs/decisions.md`).
