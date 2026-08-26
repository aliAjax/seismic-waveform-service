FROM golang:1.23 AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /out/seismicd ./cmd/seismicd
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/seismicd /seismicd
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/seismicd"]
