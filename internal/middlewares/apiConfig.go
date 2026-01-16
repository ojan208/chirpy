package middlewares

import "sync/atomic"

type ApiConfig struct {
	ServerHitCount atomic.Int32
}
