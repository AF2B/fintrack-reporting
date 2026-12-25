FROM golang:1.27.5-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /app ./cmd/fintrack-reporting

FROM alpine:3.24 AS typst
RUN apk add --no-cache xz
COPY scripts/install-typst.sh /
RUN /install-typst.sh /out

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /app /app
COPY --from=typst /out/typst /typst
COPY fonts /fonts
ENV TYPST_BINARY=/typst FONTS_DIR=/fonts
EXPOSE 8083 9093
ENTRYPOINT ["/app"]
CMD ["serve"]
