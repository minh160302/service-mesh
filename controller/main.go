package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"

	"meshctl/controller/internal/sampling"
)

var samplingCfg *sampling.Config

func main() {
	configPath := os.Getenv("LOG_SAMPLING_CONFIG_PATH")
	cfg, err := sampling.Load(configPath)
	if err != nil {
		log.Printf("WARN: failed to load log-sampling config from %q: %v", configPath, err)
		cfg, err = sampling.Load("")
		if err != nil {
			log.Fatalf("failed to load log-sampling config (even after fallback): %v", err)
		}
	}
	samplingCfg = cfg

	log.Printf("Controller API Started! config_path=%q log-sampling defaults: enabled=%v sample_rate=%0.3f", configPath, cfg.Defaults.Enabled, cfg.Defaults.SampleRate)

	r := gin.Default()
	r.GET("/ping", ping)
	r.GET("/sampling", getSampling)
	
	if err := r.Run(":20250"); err != nil {
		log.Fatalf("failed to start HTTP server: %v", err)
	}
}

func ping(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "ping",
	})
}

func getSampling(c *gin.Context) {
	if samplingCfg == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "sampling config not loaded"})
		return
	}
	c.JSON(http.StatusOK, samplingCfg)
}
