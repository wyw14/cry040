package config

import (
	"github.com/spf13/viper"
	"time"
)

type Runtime struct {
	Bind, DatabaseURL, SampleRoot string
	ScanTimeout                   time.Duration
	MaxUnpackBytes                int64
}

func RuntimeFromEnvironment() Runtime {
	v := viper.New()
	v.SetEnvPrefix("QUALITY")
	v.AutomaticEnv()
	v.SetDefault("BIND", ":8080")
	v.SetDefault("SAMPLE_ROOT", "./sample-workspaces")
	v.SetDefault("SCAN_TIMEOUT", "30s")
	v.SetDefault("MAX_UNPACK_BYTES", int64(50<<20))
	return Runtime{v.GetString("BIND"), v.GetString("DATABASE_URL"), v.GetString("SAMPLE_ROOT"), v.GetDuration("SCAN_TIMEOUT"), v.GetInt64("MAX_UNPACK_BYTES")}
}
