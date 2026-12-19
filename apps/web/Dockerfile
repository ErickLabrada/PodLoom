# syntax=docker/dockerfile:1
# Build context: repository root (the pnpm lockfile and workspace live there).

FROM node:24-alpine
WORKDIR /repo
RUN corepack enable

COPY package.json pnpm-lock.yaml pnpm-workspace.yaml ./
COPY apps/web/package.json apps/web/
RUN pnpm install --frozen-lockfile --filter podloom-web

COPY apps/web apps/web

EXPOSE 5173
CMD ["pnpm", "--filter", "podloom-web", "dev", "--host", "0.0.0.0", "--port", "5173", "--strictPort"]
