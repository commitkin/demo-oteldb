package prometheusremotewritereceiver

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/collector/confmap"
)

func TestConfigUnmarshalCustomFields(t *testing.T) {
	cfg := createDefaultConfig().(*Config)
	conf := confmap.NewFromStringMap(map[string]any{
		"endpoint":       "localhost:19300",
		"time_threshold": "100000h",
	})
	require.NoError(t, conf.Unmarshal(cfg))
	require.Equal(t, 100000*time.Hour, cfg.TimeThreshold)
	require.Equal(t, "localhost:19300", cfg.NetAddr.Endpoint)
}
