# ビルドは手元の CPU のまま行い、Go のクロスコンパイルで対象の CPU 向けにする
FROM --platform=$BUILDPLATFORM golang:1.27.5 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG TARGETOS TARGETARCH
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -o /out/api ./cmd/api
RUN mkdir /out/data

FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=build /out/api /api
COPY --from=build --chown=nonroot:nonroot /out/data /data
ENV ADDR=:8080 DB_PATH=/data/tasks.db
EXPOSE 8080
ENTRYPOINT ["/api"]
