FROM golang:1.26.12-bookworm AS build
WORKDIR /src
COPY go.mod ./
COPY cmd/fixture ./cmd/fixture
COPY internal/fixture ./internal/fixture
RUN CGO_ENABLED=0 GOPROXY=off go build -mod=readonly -trimpath -o /fixture ./cmd/fixture

FROM scratch
COPY --from=build /fixture /fixture
USER 65532:65532
ENTRYPOINT ["/fixture"]
