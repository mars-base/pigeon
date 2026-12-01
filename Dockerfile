FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG VERSION=0.1.0
RUN CGO_ENABLED=0 go build -trimpath \
    -ldflags "-s -w -X github.com/mars-base/pigeon/internal/version.Version=${VERSION}" \
    -o /out/pigeon ./cmd/pigeon

FROM alpine:3.21
RUN apk add --no-cache ca-certificates \
    && adduser -D -u 1000 pigeon \
    && mkdir -p /data && chown pigeon /data
COPY --from=build /out/pigeon /usr/local/bin/pigeon
USER pigeon
ENV PIGEON_ADDR=0.0.0.0:8787 \
    PIGEON_DATA=/data
VOLUME /data
EXPOSE 8787
ENTRYPOINT ["pigeon"]
CMD ["serve"]