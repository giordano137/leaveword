# syntax=docker/dockerfile:1

FROM --platform=$BUILDPLATFORM node:26-trixie-slim@sha256:0266f6c9d930c7e62881a56f737231ea23fc02b0e96703da0784a09032f71389 AS widget
WORKDIR /src/widget
COPY widget/package.json widget/pnpm-lock.yaml widget/pnpm-workspace.yaml ./
RUN npm install --global pnpm@12.6.0 && pnpm install --frozen-lockfile
COPY widget/ ./
RUN pnpm run build

FROM --platform=$BUILDPLATFORM node:26-trixie-slim@sha256:0266f6c9d930c7e62881a56f737231ea23fc02b0e96703da0784a09032f71389 AS dashboard
WORKDIR /src/dashboard
COPY dashboard/package.json dashboard/pnpm-lock.yaml dashboard/pnpm-workspace.yaml ./
RUN npm install --global pnpm@12.6.0 && pnpm install --frozen-lockfile
COPY dashboard/ ./
# The preview runs the widget's own source.
COPY widget/src/ ../widget/src/
RUN pnpm run build

# go-sqlite3 is C code, so the server needs cgo. The Debian release must match
# the one of the final image because of the C library.
FROM golang:1.27.4-trixie@sha256:0265811751813d84b20ece57dc7af6c2f9832595c5e8dc3d138f05aca9f9bf28 AS server
WORKDIR /src/server
COPY server/go.mod server/go.sum ./
RUN go mod download
COPY server/ ./
COPY --from=widget /src/server/internal/widgetjs/dist/widget.js internal/widgetjs/dist/
COPY --from=dashboard /src/server/internal/dashboardui/dist/ internal/dashboardui/dist/
RUN CGO_ENABLED=1 go build -trimpath -ldflags="-s -w" -o /out/leaveword ./cmd/leaveword \
 && mkdir /out/data

FROM gcr.io/distroless/base-debian13:nonroot@sha256:7088bf1cdc94a65af4e0d5ad94518ed489a372dec1ece38ff4411c6c15fb5864
COPY --from=server /out/leaveword /usr/local/bin/leaveword
# A new named volume takes over the owner of this directory.
COPY --from=server --chown=nonroot:nonroot /out/data /data
ENV DATABASE_PATH=/data/leaveword.db LISTEN_ADDR=0.0.0.0:8080
VOLUME /data
EXPOSE 8080
ENTRYPOINT ["leaveword"]
CMD ["serve"]
