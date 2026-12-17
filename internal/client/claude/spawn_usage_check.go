package claude

import "context"

// SpawnUsageCheck runs `claude -p /usage` and returns its stream-json output for usage.Read.
func SpawnUsageCheck(ctx context.Context) ([]byte, error) {
	return claudeCommandWithNightcap(ctx, "-p", "/usage", "--output-format", "stream-json", "--verbose").Output()
}
