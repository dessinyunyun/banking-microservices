FROM node:22-alpine AS build
WORKDIR /app
ARG APP
COPY ${APP}/package*.json ./
RUN --mount=type=cache,target=/root/.npm npm ci --no-audit --no-fund
COPY ${APP}/ ./
ENV NODE_OPTIONS=--max-old-space-size=1024
RUN if [ "$APP" = "frontend" ]; then cp .env.example .env.production; else export VITE_API_URL=http://iam.localhost:8081/api/v1 VITE_APP_NAME=IAM; fi; npm run build
FROM nginx:alpine
COPY infrastructure/server/nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /app/dist/ /usr/share/nginx/html/
