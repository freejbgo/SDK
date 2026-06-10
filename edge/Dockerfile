FROM node:20-alpine
WORKDIR /app
COPY package*.json ./
RUN npm install --production=false
COPY . .
RUN npm run build
RUN mkdir -p .cache
EXPOSE 8080
CMD ["node", "dist/index.js"]
