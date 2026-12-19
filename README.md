<p align="center">
  <img src="apps/web/public/favicon.svg" alt="PodLoom logo" width="64" height="64">
</p>

<h1 align="center">PodLoom</h1>

<p align="center">
  An open-source home for your team's software projects: plan the work, write it down and review the code in one place.
</p>

![PodLoom sign-in page](docs/images/login-dark.jpg)

## What works today

- Sign-in with refresh tokens and logout.
- Accounts created by admins, with a forced first password change.
- Roles, plus temporary permissions for individual users.
- A Roles page to create, edit and delete roles.
- Profile editing with picture upload (S3-compatible or local storage).
- Dark and light themes.

![Roles page](docs/images/roles.jpg)

## Coming next

Planned, not built yet:

- **Code review:** track reviews and approvals inside the project.
- **Kanban boards:** plan and move work from backlog to done.
- **Docs:** specs, decisions and notes kept next to the work.

## Quick start

Copy `.env.example` to `.env` and fill it in, then run:

```sh
wsl docker compose up --build
```

Open `http://localhost:5173`. The database is recreated on every start with
one account per role; [DEVELOPMENT.md](DEVELOPMENT.md) lists them and covers
running without Docker, the API and the tests.

Built with Go, PostgreSQL, Redis and React + TypeScript (Vite, pnpm).

## Credits and license

Icons and fonts are listed in [CREDITS.md](CREDITS.md). License: to be decided.
