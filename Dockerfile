FROM golang:alpine AS build

WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY *.go .
COPY internal internal

RUN CGO_ENABLED=0 go build -o rvdl-server

FROM alpine:edge

RUN apk add --no-cache ffmpeg

WORKDIR /var/lib/rvdl

COPY --from=build /app/rvdl-server /usr/local/bin

EXPOSE 8080

ENTRYPOINT ["rvdl-server"]
