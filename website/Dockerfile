# syntax=docker/dockerfile:1

# Install dependencies from the committed bun.lock.
FROM oven/bun:1.4.2 AS deps
WORKDIR /app
COPY package.json bun.lock ./
RUN bun install --frozen-lockfile

# Build with Node 22 (Astro 6 requires Node >= 22.12).
FROM node:22-bookworm-slim AS build
ARG KITE_SITE_URL=""
ENV KITE_SITE_URL=${KITE_SITE_URL}
WORKDIR /app
COPY --from=deps /app/node_modules ./node_modules
COPY . .
RUN npm run build

# Serve the static output with Nginx.
FROM nginx:1.27-alpine AS runtime
COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /app/dist /usr/share/nginx/html
EXPOSE 80
