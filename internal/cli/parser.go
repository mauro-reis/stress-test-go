package cli

import (
	"errors"
	"flag"
	"net/url"
)

type Config struct {
	URL         string
	Requests    int
	Concurrency int
}

func ParseArgs() (*Config, error) {
	var config Config

	flag.StringVar(&config.URL, "url", "", "URL do serviço a ser testado")
	flag.IntVar(&config.Requests, "requests", 0, "Número total de requests")
	flag.IntVar(&config.Concurrency, "concurrency", 0, "Número de chamadas simultâneas")

	flag.Parse()

	if err := validateConfig(&config); err != nil {
		return nil, err
	}

	return &config, nil
}

func validateConfig(config *Config) error {
	if config.URL == "" {
		return errors.New("URL é obrigatória (--url)")
	}

	if _, err := url.ParseRequestURI(config.URL); err != nil {
		return errors.New("URL inválida")
	}

	if config.Requests <= 0 {
		return errors.New("número de requests deve ser maior que 0 (--requests)")
	}

	if config.Concurrency <= 0 {
		return errors.New("concorrência deve ser maior que 0 (--concurrency)")
	}

	if config.Concurrency > config.Requests {
		return errors.New("concorrência não pode ser maior que o número total de requests")
	}

	return nil
}
