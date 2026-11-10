package internal

import (
	"slices"
	"strings"

	"github.com/yendo-eng/remuda/internal/util"
)

// isolatedSessionEnvNames is the session.AgentStart ForwardEnv of an agent's
// launch.
func isolatedSessionEnvNames(extraEnvNames, launchEnvNames []string) []string {
	var names []string
	for _, name := range slices.Concat(extraEnvNames, launchEnvNames) {
		name = strings.TrimSpace(name)
		if util.IsValidEnvVarName(name) {
			names = append(names, name)
		}
	}
	return names
}
