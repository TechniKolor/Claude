# The hosted Technikolor core (remote MCP server) as one small container.
# Build context: this folder (plugins/anytime-fitness/core).
FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY af ./af
COPY mcp ./mcp
COPY hosted ./hosted
COPY cmd ./cmd
RUN go vet ./... && go test ./... && \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /technikolor-core-server ./cmd/technikolor-core-server

FROM gcr.io/distroless/static-debian12
COPY --from=build /technikolor-core-server /technikolor-core-server
ENV DATA_DIR=/data PORT=8080
EXPOSE 8080
ENTRYPOINT ["/technikolor-core-server"]
CMD ["serve"]
