FROM golang:1.27-alpine AS build
ARG APP_VERSION=dev
WORKDIR /src
COPY go.mod ./
COPY internal ./internal
COPY 14-observability/observable-api ./14-observability/observable-api
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X main.version=${APP_VERSION}" -o /observable-api ./14-observability/observable-api

FROM scratch
USER 65532:65532
COPY --from=build /observable-api /observable-api
EXPOSE 8084
ENV OBSERVABILITY_ADDR=:8084
ENTRYPOINT ["/observable-api"]
