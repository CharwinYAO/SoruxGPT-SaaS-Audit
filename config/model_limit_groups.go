package config

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// ModelLimitGroup uses its first member as the shared bucket's model key.
type ModelLimitGroup struct {
	Key   string
	Count int
	Per   time.Duration
}

// ParseModelLimitGroups indexes "model-a,model-b=10/5h;model-c,model-d=40/3h"
// by uppercase model name. A model can belong to only one group.
func ParseModelLimitGroups(raw string) (map[string]ModelLimitGroup, error) {
	groups := make(map[string]ModelLimitGroup)
	for _, entry := range strings.Split(raw, ";") {
		if strings.TrimSpace(entry) == "" {
			continue
		}
		members, rate, ok := strings.Cut(entry, "=")
		if !ok || !strings.Contains(members, ",") {
			return nil, fmt.Errorf("expected model-a,model-b=count/duration, got %q", entry)
		}
		count, period, _ := strings.Cut(rate, "/")
		n, err := strconv.Atoi(strings.TrimSpace(count))
		if err != nil || n <= 0 {
			return nil, fmt.Errorf("invalid count in %q", entry)
		}
		per, err := time.ParseDuration(strings.TrimSpace(period))
		if err != nil || per <= 0 {
			return nil, fmt.Errorf("invalid duration in %q", entry)
		}
		group := ModelLimitGroup{Count: n, Per: per}
		for _, name := range strings.Split(members, ",") {
			model := strings.ToUpper(strings.TrimSpace(name))
			if model == "" {
				return nil, fmt.Errorf("empty model in %q", entry)
			}
			if _, exists := groups[model]; exists {
				return nil, fmt.Errorf("duplicate model %q", model)
			}
			if group.Key == "" {
				group.Key = model
			}
			groups[model] = group
		}
	}
	return groups, nil
}
