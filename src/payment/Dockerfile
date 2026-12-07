FROM node:22-alpine AS build

WORKDIR /app
COPY . .

COPY package.json ./

RUN npm install

FROM