FROM node:20-alpine
WORKDIR /app
COPY package.json package-lock.json ./
COPY edge/package.json ./edge/
RUN npm ci --workspace=sdk-shield-edge --include-workspace-root=false 2>/dev/null || npm install --workspace=sdk-shield-edge
COPY edge/ ./edge/
WORKDIR /app/edge
RUN npm run build
RUN mkdir -p .cache
EXPOSE 8080
CMD ["node", "dist/index.js"]
