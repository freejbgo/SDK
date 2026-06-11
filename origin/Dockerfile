FROM node:20-alpine
WORKDIR /app
COPY package.json package-lock.json ./
COPY origin/package.json ./origin/
RUN npm ci --workspace=sdk-shield-origin --include-workspace-root=false 2>/dev/null || npm install --workspace=sdk-shield-origin
COPY origin/ ./origin/
WORKDIR /app/origin
EXPOSE 4000
CMD ["npx", "tsx", "src/index.ts"]
