FROM golang:1.25-alpine AS builder

WORKDIR /app
COPY . .
RUN go build -o server .

FROM node:24-alpine AS vue-builder
WORKDIR /app
COPY ./app .
RUN npm install

ENV NODE_ENV=production
RUN npm run build


FROM alpine:latest
WORKDIR /root/
COPY --from=builder /app/server .
COPY --from=vue-builder /app/dist ./app/dist
EXPOSE 8080
CMD ["./server"]
