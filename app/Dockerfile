FROM node:24 AS build

WORKDIR /app

COPY package.json package-lock.json pnpm-lock.yaml ./
RUN npm install -g pnpm && pnpm install

COPY . .
RUN pnpm build

FROM node:24-alpine AS run

WORKDIR /app

COPY --from=build /app/build ./build

EXPOSE 3000

CMD ["node", "build/index.js"]