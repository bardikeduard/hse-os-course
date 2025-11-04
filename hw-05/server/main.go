package main

import (
	"context"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/kelseyhightower/envconfig"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

const (
	contextFilePrefixKey = "file"
	filePermissions      = 0755
)

type serverConfig struct {
	Address  string `envconfig:"ADDRESS" required:"true"`
	Endpoint string `envconfig:"ENDPOINT" required:"true"`
	FilePath string `envconfig:"FILE_PATH" required:"true"`
}

func handler(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	log.Info().Msg("handling new request")

	filePrefix, ok := r.Context().Value(contextFilePrefixKey).(string)
	if !ok {
		log.Error().Msg("cannot get filePrefix from ctx")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	filename, err := io.ReadAll(r.Body)
	if err != nil {
		log.Error().Err(err).Msg("io.ReadAll(r.Body)")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	file, err := os.OpenFile(filePrefix+string(filename)+".txt", os.O_CREATE|os.O_WRONLY, filePermissions)
	if err != nil {
		log.Fatal().Err(err).Msg("os.Open")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	defer file.Close()

	w.WriteHeader(http.StatusOK)
}

func main() {
	logWriter := zerolog.ConsoleWriter{
		Out:        os.Stdout,
		TimeFormat: time.StampMicro,
	}
	log.Logger = zerolog.New(logWriter).Level(zerolog.InfoLevel).With().Timestamp().Logger()

	cfg := &serverConfig{}
	if err := envconfig.Process("SERVER", cfg); err != nil {
		log.Fatal().Err(err).Msg("envconfig.Process")
	}

	http.HandleFunc(cfg.Endpoint, func(w http.ResponseWriter, r *http.Request) {
		handler(w, r.WithContext(context.WithValue(context.Background(), contextFilePrefixKey, cfg.FilePath)))
	})

	http.ListenAndServe(cfg.Address, nil)
}
