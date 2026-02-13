FROM golang:1.25.4

RUN apt-get update && apt-get install -y git

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod tidy
COPY . .
RUN go build -o main ./cmd/api
EXPOSE 8080
CMD ["./main"]