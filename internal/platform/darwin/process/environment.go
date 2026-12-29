//go:build darwin

package process

import "ghost-silicon/internal/platform/envblock"

type EnvBuilder = envblock.Builder

func NewEnvBuilder() *EnvBuilder { return envblock.New() }
