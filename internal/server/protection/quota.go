package protection

import "fmt"

type QuotaLimits struct {
	MaxPages        int   `json:"maxPages"`
	MaxStorageBytes int64 `json:"maxStorageBytes"`
	MaxMembers      int   `json:"maxMembers"`
	MaxActiveTokens int   `json:"maxActiveTokens"`
}

func DefaultQuotas() QuotaLimits {
	return QuotaLimits{
		MaxPages:        500,
		MaxStorageBytes: 256 * 1024 * 1024, // 256 MiB per org default
		MaxMembers:      100,
		MaxActiveTokens: 50,
	}
}

type QuotaExceededError struct {
	Quota   string
	Current int64
	Limit   int64
}

func (e *QuotaExceededError) Error() string {
	return fmt.Sprintf("organization quota %s exceeded (%d/%d)", e.Quota, e.Current, e.Limit)
}
