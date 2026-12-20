#-- stage 1:builder
FROM golang:alpine AS builder
WORKDIR /app
COPY ./go.mod /app
COPY ./go.sum /app
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o server .

#-- stage 2:run
FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/server .
EXPOSE 8080
CMD ["./server"]