# syntax=docker/dockerfile:1
#
# NUVORA — imagem de produção.
# Compila o frontend e o servidor dentro do Docker, por isso só é preciso
# ter o Docker instalado:  docker compose up -d --build

## 1) Frontend (Vue + Vite)
FROM node:24-alpine AS frontend
WORKDIR /src/frontend
RUN corepack enable
COPY frontend/package.json frontend/pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile
COPY frontend/ ./
RUN pnpm run build

## 2) Servidor (Go) — embute o frontend compilado no binário
FROM golang:1.25-alpine AS backend
WORKDIR /src
ARG VERSION=dev
ARG COMMIT=local
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=frontend /src/frontend/dist ./frontend/dist
RUN CGO_ENABLED=0 go build -trimpath \
      -ldflags="-s -w -X 'nuvora/version.Version=${VERSION}' -X 'nuvora/version.CommitSHA=${COMMIT}'" \
      -o /out/nuvora .

## 3) Dependências de runtime
FROM alpine:3.23 AS fetcher
RUN apk --no-cache add ca-certificates mailcap tini-static && \
    wget -O /JSON.sh https://raw.githubusercontent.com/dominictarr/JSON.sh/0d5e5c77365f63809bf6e77ef44a1f34b0e05840/JSON.sh

## 4) Runtime mínimo
FROM busybox:1.37.0-musl

LABEL org.opencontainers.image.title="NUVORA" \
      org.opencontainers.image.description="NUVORA — gestão de ficheiros na nuvem" \
      org.opencontainers.image.licenses="Apache-2.0"

ENV UID=1000
ENV GID=1000

RUN addgroup -g $GID user && \
    adduser -D -u $UID -G user user

COPY --chown=user:user --from=backend /out/nuvora /bin/nuvora
COPY --chown=user:user docker/common/ /
COPY --chown=user:user docker/alpine/ /
COPY --chown=user:user --from=fetcher /sbin/tini-static /bin/tini
COPY --from=fetcher /JSON.sh /JSON.sh
COPY --from=fetcher /etc/ca-certificates.conf /etc/ca-certificates.conf
COPY --from=fetcher /etc/ca-certificates /etc/ca-certificates
COPY --from=fetcher /etc/mime.types /etc/mime.types
COPY --from=fetcher /etc/ssl /etc/ssl

RUN mkdir -p /config /database /srv && \
    chown -R user:user /config /database /srv && \
    chmod +x /healthcheck.sh /init.sh

HEALTHCHECK --start-period=2s --interval=5s --timeout=3s CMD /healthcheck.sh

USER user

VOLUME /srv /config /database

EXPOSE 80

ENTRYPOINT [ "tini", "--", "/init.sh" ]
