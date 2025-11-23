package main

import (
	"flag"
	"fmt"
	"log"

	"github.com/go-chi/chi/v5"
	httpSrv "github.com/kirmala/23-11-2025/api/http"
	pkgHTTP "github.com/kirmala/23-11-2025/pkg/http"
	"github.com/kirmala/23-11-2025/repository/cache"
	"github.com/kirmala/23-11-2025/usecase/service"
)

var httpHost = flag.String("httphost", "0.0.0.0", "this is http server host")
var httpPort = flag.String("httpport", "8080", "this is http server port")

var repoFilepath = flag.String("repopath", "./repository/cache/links.json", "this is filepath for repository json")

func main() {
	flag.Parse()
	httpAddr := fmt.Sprintf("%s:%s", *httpHost, *httpPort)

	linksRepo, err := cache.NewLinks(*repoFilepath)
	if err != nil {
		log.Fatal(err)
	}

	linksService := service.NewLinks(linksRepo)
	linksHandler := httpSrv.NewLinks(linksService)

	r := chi.NewRouter()
	linksHandler.WithLinksHandlers(r)
	log.Printf("server started on %s", httpAddr)
	if err := pkgHTTP.CreateAndRunServer(r, httpAddr); err != nil {
		log.Fatalf("running server: %v", err)
	}
}
