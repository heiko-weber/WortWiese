FROM --platform=$BUILDPLATFORM golang:1.22-alpine AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .

ARG TARGETOS
ARG TARGETARCH
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -o /out/wortwiese ./cmd/wortwiese \
    && mkdir -p /out/data \
    && chmod 0770 /out/data

FROM scratch
COPY --from=build /out/wortwiese /wortwiese
COPY --from=build --chown=65532:65532 /out/data /data

USER 65532:65532
VOLUME ["/data"]
EXPOSE 8181
ENTRYPOINT ["/wortwiese"]
CMD ["-listen-host", "0.0.0.0", "-data-dir", "/data"]
