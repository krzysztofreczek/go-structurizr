package main

import (
	"os"

	"github.com/jaegertracing/jaeger/examples/hotrod/pkg/log"
	"github.com/jaegertracing/jaeger/examples/hotrod/services/frontend"
	"github.com/krzysztofreczek/go-structurizr/pkg/scraper"
	"github.com/krzysztofreczek/go-structurizr/pkg/view"
	"go.opentelemetry.io/otel"
	"go.uber.org/zap"
)

func main() {
	s := buildScraper()

	svcStructure := s.Scrape(frontend.NewServer(
		frontend.ConfigOptions{
			FrontendHostPort: "127.0.0.1:8080",
			DriverHostPort:   "127.0.0.1:8081",
			CustomerHostPort: "127.0.0.1:8082",
			RouteHostPort:    "127.0.0.1:8083",
		},
		otel.GetTracerProvider(),
		log.NewFactory(zap.NewNop()),
	))

	f, err := os.Create(".out/output.plantuml")
	if err != nil {
		panic(err)
	}

	defer func() {
		_ = f.Close()
	}()

	v := buildView()
	err = v.RenderStructureTo(svcStructure, f)
	if err != nil {
		panic(err)
	}
}

func buildScraper() scraper.Scraper {
	s, err := scraper.NewScraperFromConfigFile("scraper.yaml")
	if err != nil {
		panic(err)
	}
	return s
}

func buildView() view.View {
	v, err := view.NewViewFromConfigFile("scraper.yaml")
	if err != nil {
		panic(err)
	}
	return v
}
