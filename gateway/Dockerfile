FROM node:20-alpine
WORKDIR /app
COPY package.json package-lock.json ./
COPY gateway/package.json ./gateway/
RUN npm ci --workspace=sdk-shield-gateway --include-workspace-root=false 2>/dev/null || npm install --workspace=sdk-shield-gateway
COPY gateway/ ./gateway/
WORKDIR /app/gateway
RUN npm run build
EXPOSE 3002
CMD ["node", "dist/index.js"]
