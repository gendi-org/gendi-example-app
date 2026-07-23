package bootstrap

import (
	"os"
	"testing"
)

type sampleConfig struct {
	Listen string `long:"listen" env:"LISTEN_ADDR" default:":8080" di-param:"http.listen_addr"`
}

func TestParseConfigReadsEnv(t *testing.T) {
	t.Setenv("LISTEN_ADDR", ":9090")
	os.Args = []string{"test"}
	cfg, err := ParseConfig[sampleConfig]()
	if err != nil {
		t.Fatalf("ParseConfig: %v", err)
	}
	if cfg.Listen != ":9090" {
		t.Errorf("Listen = %q, want :9090", cfg.Listen)
	}
}
