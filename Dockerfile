git pul# Multi-stage Dockerfile pour FootDB
# Stage 1: Builder
FROM golang:1.22-alpine AS builder

# Variables de build
ARG VERSION=dev
ARG BUILD_TIME

# Installer les dépendances de build
RUN apk add --no-cache git make

# Définir le répertoire de travail
WORKDIR /build

# Copier les fichiers de dépendances
COPY go.mod go.sum ./

# Télécharger les dépendances
RUN go mod download && go mod verify

# Copier tout le code source
COPY . .

# Build le binaire avec optimisations
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-s -w -X main.Version=${VERSION} -X main.BuildTime=${BUILD_TIME}" \
    -a -installsuffix cgo \
    -o footdb-server \
    cmd/server/main.go

# Vérifier que le binaire est créé
RUN ls -lh footdb-server && chmod +x footdb-server

# Stage 2: Runtime
FROM alpine:latest

# Ajouter des metadata
LABEL maintainer="FootDB Team"
LABEL description="FootDB - Time Series Database for Football Analytics"
LABEL version="${VERSION}"

# Installer les dépendances runtime (certificats SSL)
RUN apk --no-cache add ca-certificates tzdata

# Créer un utilisateur non-root
RUN addgroup -g 1000 footdb && \
    adduser -D -u 1000 -G footdb footdb

# Définir le répertoire de travail
WORKDIR /app

# Copier le binaire depuis le builder
COPY --from=builder /build/footdb-server .

# Changer le propriétaire
RUN chown -R footdb:footdb /app

# Utiliser l'utilisateur non-root
USER footdb

# Exposer le port 8080
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

# Commande par défaut
CMD ["./footdb-server"]
