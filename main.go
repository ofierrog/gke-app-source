package main

import (
    "fmt"
    "log"
    "net/http"
    "os"
)

func main() {
    // Kubernetes pass the name of Pod as an environment variable.
    // Read it to show it within the message.
    podName := os.Getenv("POD_NAME")
    if podName == "" {
        podName = "unknown"
    }

    http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        fmt.Fprintf(w, "¡Hi, DevOps! This response comes from Pod: %s", podName)
    })

    log.Println("Web server starting in port 8080...")
    if err := http.ListenAndServe(":8080", nil); err!= nil {
        log.Fatalf("Error when starting server: %s", err)
    }
}
