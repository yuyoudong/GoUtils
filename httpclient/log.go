package httpclient

import (
	"bytes"
	"context"
	"encoding/hex"
	"fmt"

	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/telemetry/log"
)

// LogBody logs a body output that could be either JSON or protobuf. It
// explicitly guards against allocating a new string for the body output unless
// necessary. Uses a simple heuristic to determine whether the body is
// printable.
func LogBody(ctx context.Context, prefix string, body []byte) {
	if bytes.IndexFunc(body, func(r rune) bool {
		return r < 0x0a
	}) != -1 {
		log.WithContext(ctx).Infof("%s:\n%s", prefix, truncateBody10K(hex.Dump(body)))
		return
	}

	log.WithContext(ctx).Infof("%s: %s", prefix, truncateBody10K(string(body)))
}

// truncateBody10K truncates body to 10K.
func truncateBody10K(body string) string {
	const max = 10 << 10
	if len(body) <= max {
		return body
	}
	return body[:max] + fmt.Sprintf(" [truncated %d chars]", len(body)-max)
}
