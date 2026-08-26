package ids

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"sync/atomic"
	"time"
)

var sequence atomic.Uint64

func New(prefix string) string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	n := sequence.Add(1)
	return fmt.Sprintf("%s-%s-%d-%d", prefix, hex.EncodeToString(b[:4]), time.Now().UnixNano(), n)
}
func NormalizeStation(v string) string { return strings.ToUpper(strings.TrimSpace(v)) }
func NormalizeChannel(v string) string { return strings.ToUpper(strings.TrimSpace(v)) }
func Key(network, station, channel string) string {
	return NormalizeStation(network) + "." + NormalizeStation(station) + "." + NormalizeChannel(channel)
}
func IsValid(v string) bool { return len(v) > 0 && len(v) < 128 && !strings.ContainsAny(v, " \t\r\n") }
