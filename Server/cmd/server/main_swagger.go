//go:build !noswagger

package main

import (
	"fmt"

	"wf-server/internal/config"
	"wf-server/docs"
)

func setupSwaggerHost(cfg *config.Config) {
	host := cfg.Server.Host
	if host == "" {
		host = "localhost"
	}
	docs.SwaggerInfo.Host = fmt.Sprintf("%s:%d", host, cfg.Server.Port)
}
