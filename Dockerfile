# syntax=docker/dockerfile:1

FROM golang:1.27.5@sha256:3e9fdd830830e9c6005d172aefd8a14aa1fd193c9975c6cb244b7810173f6d1a AS build

WORKDIR /src

COPY go.mod ./
RUN go mod download

COPY cmd ./cmd
COPY internal ./internal

RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/tbxm ./cmd/tbxm

FROM scratch

COPY --from=build /out/tbxm /tbxm

ENV TBXM_HOST=0.0.0.0 \
    TBXM_PORT=8000 \
    TBXM_ROOT=/var/www/tbxm \
    TBXM_COMPRESSION=true \
    TBXM_MAINTENANCE=false

EXPOSE 8000

USER 65532:65532

ENTRYPOINT ["/tbxm"]
