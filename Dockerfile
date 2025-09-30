FROM golang:1.22-alpine AS build
WORKDIR /src
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod \
--mount=type=cache,target=/root/.cache/go-build \
go build -o /out/server ./cmd/server


FROM alpine:3.20
WORKDIR /app
COPY --from=build /out/server /app/server
COPY web /app/web
COPY inputs /app/inputs
ENV ADDR=:8080
EXPOSE 8080
ENTRYPOINT ["/app/server"]