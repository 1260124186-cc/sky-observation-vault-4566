package config

type Options struct {
	Address         string
	ShutdownSeconds int
}

func DefaultOptions() Options { return Options{Address: fallbackAddress, ShutdownSeconds: 5} }
func (o Options) Valid() bool { return o.Address != "" && o.ShutdownSeconds > 0 }
