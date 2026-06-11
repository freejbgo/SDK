FROM node:20-alpine AS build
WORKDIR /app
COPY package.json package-lock.json ./
COPY console/package.json ./console/
RUN npm ci --workspace=sdk-shield-console --include-workspace-root=false 2>/dev/null || npm install --workspace=sdk-shield-console
COPY console/ ./console/
WORKDIR /app/console
RUN npm run build

FROM nginx:alpine
COPY --from=build /app/console/dist /usr/share/nginx/html
COPY console/nginx.conf /etc/nginx/conf.d/default.conf
EXPOSE 80
