FROM node:20-alpine
WORKDIR /app
COPY package*.json ./
RUN npm install --production=false
COPY . .
RUN npm run build
ENV DATA_DIR=/app/data
RUN mkdir -p /app/data
EXPOSE 3001
CMD ["node", "dist/index.js"]
