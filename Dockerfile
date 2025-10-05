# Build stage
FROM golang:1.25 AS build-stage

WORKDIR /usr/src/app

COPY go.mod go.sum ./
RUN go mod download && go mod verify

COPY *.go ./
# 記録用ディレクトリの作成
RUN mkdir /usr/src/app/histories
RUN CGO_ENABLED=0 GOOS=linux go build -o /app
RUN go build -v -o /usr/local/bin/app ./...

# Prd stage
FROM gcr.io/distroless/base-debian11 AS prd-stage

WORKDIR /
COPY --from=build-stage /app /app
COPY --from=build-stage /usr/src/app/histories /histories
CMD ["/app"]
