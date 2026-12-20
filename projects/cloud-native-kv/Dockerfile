FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY internal ./internal
COPY projects/cloud-native-kv ./projects/cloud-native-kv
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /cloud-native-kv ./projects/cloud-native-kv

FROM scratch
USER 65532:65532
COPY --from=build /cloud-native-kv /cloud-native-kv
EXPOSE 8085
ENV KV_ADDR=:8085
ENTRYPOINT ["/cloud-native-kv"]
