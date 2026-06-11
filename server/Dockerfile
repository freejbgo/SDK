FROM node:20-alpine
WORKDIR /app
COPY package.json package-lock.json ./
COPY server/package.json ./server/
RUN npm ci --workspace=sdk-shield-server --include-workspace-root=false 2>/dev/null || npm install --workspace=sdk-shield-server
COPY server/ ./server/
WORKDIR /app/server
RUN npm run build
ENV DATA_DIR=/app/server/data
RUN mkdir -p /app/server/data
EXPOSE 3001
CMD ["node", "dist/index.js"]
