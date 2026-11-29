package main

import (
    "flag"
    "net/http"

    "github.com/ElSennio/go-musthave-shortener-tpl/internal/config"
    "github.com/ElSennio/go-musthave-shortener-tpl/internal/service"
)

func main() {
    flag.Parse()

    service := services.NewURLService()
    router := services.NewRouter(service)

    err := http.ListenAndServe(config.ConfigFlags.ServerAddress, router)
    if err != nil {
        panic(err)
    }
}