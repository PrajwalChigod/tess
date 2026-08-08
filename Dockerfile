FROM golang:1.26-bookworm

RUN apt-get update \
    && apt-get install -y --no-install-recommends tmux git ca-certificates \
    && rm -rf /var/lib/apt/lists/*

RUN go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
RUN go install github.com/go-task/task/v3/cmd/task@latest

WORKDIR /app

COPY go.mod go.sum* ./
RUN go mod download

COPY . .

CMD ["bash"]
