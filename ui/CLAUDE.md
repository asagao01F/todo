# CLAUDE.md

Guidance for Claude Code when working in this repository.

## Project overview

Frontend for the `todo` REST API. The Go API lives at the repository root (see `../CLAUDE.md`); this directory is a separate application with its own container image.

Run all `npm` commands from this `ui/` directory.

- Build tool: Vite
- UI: React 19 + TypeScript
- Linter: oxlint
- No router, state library, CSS framework, or test runner yet. Do not add one without asking.

The UI is being built step by step as a way to learn React. Prefer small, explainable changes over large generated chunks.

## Common commands

```bash
npm install        # Install dependencies
npm run dev        # Dev server with HMR (http://localhost:5173)
npm run build      # Type check (tsc -b) + production build to dist/
npm run lint       # oxlint
npm run preview    # Serve the built dist/ locally
```

## Directory layout

```
index.html          Entry HTML. Contains <div id="root"> and loads src/main.tsx
src/
  main.tsx          Mounts <App /> into #root inside <StrictMode>
  App.tsx           Root component
public/             Static files served as-is
vite.config.ts      Vite config
tsconfig.app.json   TypeScript config for src/
tsconfig.node.json  TypeScript config for vite.config.ts
```

As the app grows, use this layout:
- `src/components/` reusable components (one component per file, PascalCase file names)
- `src/api/` API client functions and request/response types
- `src/types/` shared domain types

## Backend API

- Definition: `../openapi.yaml` (the source of truth for request/response shapes)
- Endpoints: `GET /health`, `POST /todos`, `GET /todos?accountId=`, `GET /todos/{id}`, `POST /accounts`, `GET /accounts/{id}`
- Running locally: `docker compose up -d --build` at the repository root serves the API through nginx at `http://localhost/`
- To call the API from the dev server, add a `server.proxy` entry in `vite.config.ts` (e.g. `/todos` → `http://localhost`) rather than hard-coding the backend URL or relying on CORS
- Keep TypeScript types in sync with `openapi.yaml`. Do not invent fields that the API does not return

## Coding conventions

- Function components and hooks only (no class components)
- Type component props with a named `type XxxProps = { ... }`
- Avoid `any`; use `unknown` and narrow it when the shape is not known
- Follow the Rules of Hooks (enforced by oxlint)
- Use `import type` for type-only imports (`verbatimModuleSyntax` is enabled)
- Use stable, unique `key` props in lists (e.g. the todo's `id`, not the array index)
- Keep components small; lift state up only as far as needed
- Write comments in Japanese when they help explain a React concept

## Working rules

- Run `npm run build` and `npm run lint` before reporting work as done
- Commit `package-lock.json` together with any `package.json` change
- Do not commit `node_modules/` or `dist/`
- When introducing a new React concept or library, briefly explain why it is needed
- Do not push directly to main. Create a branch and open a PR
- Respond to the user in Japanese
