package main

import (
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/kelseyhightower/envconfig"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

type requestConfig struct {
	Timeout  uint64 `envconfig:"TIMEOUT" default:"1"`
	Address  string `envconfig:"ADDRESS" required:"true"`
	Endpoint string `envconfig:"ENDPOINT" required:"true"`
}

func performRequest(cfg *requestConfig) {
	body := strings.NewReader(fmt.Sprintf("%v", time.Now().Unix()))
	resp, err := http.Post(cfg.Address+cfg.Endpoint, "text/plain", body)
	if err != nil {
		log.Error().Err(err).Msg("http.Post")
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Error().Msg(fmt.Sprintf("resp.Status = %d", resp.StatusCode))
	}
}

func main() {
	logWriter := zerolog.ConsoleWriter{
		Out:        os.Stdout,
		TimeFormat: time.StampMicro,
	}
	log.Logger = zerolog.New(logWriter).Level(zerolog.InfoLevel).With().Timestamp().Logger()

	cfg := &requestConfig{}
	if err := envconfig.Process("REQUEST", cfg); err != nil {
		log.Fatal().Err(err).Msg("envconfig.Process")
	}

	ticker := time.NewTicker(time.Duration(cfg.Timeout) * time.Second)
	i := uint64(0)

	for range ticker.C {
		i++
		log.Info().Msg(fmt.Sprintf("performing request №%v", i))
		performRequest(cfg)
	}
}
