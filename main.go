package main

import (
    "fmt"
    "log"
    "net/http"
    "os"
)

func main() {
    // Kubernetes inyecta el nombre del Pod como una variable de entorno.
    // La leemos para mostrarla en el mensaje.
    podName := os.Getenv("POD_NAME")
    if podName == "" {
        podName = "desconocido"
    }

    http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        fmt.Fprintf(w, "¡Hola, DevOps! Esta respuesta viene del Pod: %s", podName)
    })

    log.Println("Servidor web iniciado en el puerto 8080...")
    if err := http.ListenAndServe(":8080", nil); err!= nil {
        log.Fatalf("Error al iniciar el servidor: %s", err)
    }
}
