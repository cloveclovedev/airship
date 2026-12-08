# Image of the airship backend. The image holds the binary and the settings
# file, and the backend listens on 8080. scripts/local.sh builds and runs the
# image with compose.yaml, for local development. home-infra's deploy steps
# run the image that CI built with deploy/compose.yaml, the production Compose
# file. scripts/deploy-check.sh runs deploy/compose.yaml locally.
FROM golang:1.27.4-alpine@sha256:70bd7ddea8b6cbe5d6943cde279d6b67feb10cc924fb9100d1d8757c1575b280 AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -o /out/airship ./cmd/airship

FROM gcr.io/distroless/static-debian13@sha256:4c2cd1dee442c9a99924a378c7c126fac8fef14771579ef567c3f2bdd7a5122a

# The backend reads config/airship.toml relative to the working directory.
WORKDIR /app
COPY --from=build /out/airship /app/airship
COPY config/airship.toml /app/config/airship.toml
EXPOSE 8080
ENTRYPOINT ["/app/airship"]
