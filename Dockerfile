# Etapa 1: compilar la API con las herramientas de Go.
FROM golang:1.27 AS compilacion

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# El binario debe ser estático para ejecutarse en distroless.
RUN CGO_ENABLED=0 go build -o /servidor .

# Etapa 2: imagen final mínima y sin usuario root.
FROM gcr.io/distroless/static-debian13:nonroot

COPY --from=compilacion /servidor /servidor

ENTRYPOINT ["/servidor"]
