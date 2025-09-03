# --- ETAPA 1: El Taller de Construcción ---
# Usamos una imagen de Go para compilar nuestro código.
FROM golang:1.24-alpine AS builder
WORKDIR /app
COPY . .
# Compilamos el código en un único archivo ejecutable.
RUN CGO_ENABLED=0 GOOS=linux go build -o /server .

# --- ETAPA 2: La Caja de Envío Final ---
# Empezamos con una imagen vacía, la más segura posible.
FROM scratch
WORKDIR /app
# Copiamos SÓLO el archivo ejecutable desde la etapa anterior.
COPY --from=builder /server .
# Le decimos al contenedor que exponga el puerto 8080.
EXPOSE 8080
# El comando para arrancar nuestra aplicación cuando se inicie el contenedor.
CMD ["/app/server"]
