FROM golang:1.27 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /pagos .

FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=build /pagos /pagos
ENTRYPOINT ["/pagos"]
