FROM golang:1.25.5-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -o /runner ./cmd/runner/

FROM node:22-alpine

RUN npm install -g @anthropic-ai/claude-code

COPY --from=builder /runner /usr/local/bin/runner

RUN mkdir -p /workspace /plugins

EXPOSE 50051

ENTRYPOINT ["runner"]
