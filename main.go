package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	httpSrv "github.com/kirmala/23-11-2025/api/http"
	pkgHTTP "github.com/kirmala/23-11-2025/pkg/http"
	ramCache "github.com/kirmala/23-11-2025/repository/cache/ram"
	"github.com/kirmala/23-11-2025/repository/json_and_ram"
	"github.com/kirmala/23-11-2025/usecase/service"
)

var httpHost = flag.String("httphost", "0.0.0.0", "this is http server host")
var httpPort = flag.String("httpport", "8080", "this is http server port")

var repoFilepath = flag.String("repopath", "./repository/json_and_ram/links.json", "this is filepath for repository json")

func main() {
	flag.Parse()
	httpAddr := fmt.Sprintf("%s:%s", *httpHost, *httpPort)

	linksRepo, err := jsonAndRam.NewLinks(*repoFilepath)
	if err != nil {
		log.Fatal(err)
	}

	linksCache := ramCache.NewLinks(30 * time.Second)
	linksService := service.NewLinks(linksRepo, linksCache)
	linksHandler := httpSrv.NewLinks(linksService)

	r := chi.NewRouter()
	linksHandler.WithLinksHandlers(r)

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	srv := pkgHTTP.New(r, httpAddr)

	go func() {
		log.Println("server started on", httpAddr)
		if err := srv.Run(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalln(err)
		}
	}()

	<-stop
	log.Println("Shutdown signal received")

	if err := srv.Shutdown(); err != nil {
		log.Println(err)
	}
}
