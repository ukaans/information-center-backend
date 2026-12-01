// Package idgen 生成 request_id / event_id。用 ULID 而非 UUID：
// 字典序即时间序，日志里能直接按时间排序。
package idgen

import (
	"crypto/rand"
	"encoding/binary"
	"time"
)

const alphabet = "0123456789ABCDEFGHJKMNPQRSTVWXYZ" // Crockford base32

// ULID 返回 26 字符的 ULID。并发安全，无依赖。
func ULID() string {
	var buf [16]byte
	ms := uint64(time.Now().UnixMilli())

	buf[0] = byte(ms >> 40)
	buf[1] = byte(ms >> 32)
	buf[2] = byte(ms >> 24)
	buf[3] = byte(ms >> 16)
	buf[4] = byte(ms >> 8)
	buf[5] = byte(ms)

	if _, err := rand.Read(buf[6:]); err != nil {
		// 退化：用纳秒补足随机位，保证唯一性优先于保密性
		binary.BigEndian.PutUint64(buf[6:14], uint64(time.Now().UnixNano()))
		binary.BigEndian.PutUint16(buf[14:], uint16(time.Now().UnixMicro()))
	}

	// 128 bit -> 26 个 base32 字符（前 2 位补零）
	var out [26]byte
	out[0] = alphabet[0]
	out[1] = alphabet[0]
	var hi uint64 = uint64(buf[0])<<48 | uint64(buf[1])<<40 | uint64(buf[2])<<32 |
		uint64(buf[3])<<24 | uint64(buf[4])<<16 | uint64(buf[5])<<8 | uint64(buf[6])
	lo := binary.BigEndian.Uint64(buf[8:])

	for i := 25; i >= 13; i-- {
		out[i] = alphabet[lo&31]
		lo >>= 5
	}
	for i := 12; i >= 2; i-- {
		out[i] = alphabet[hi&31]
		hi >>= 5
	}
	return string(out[:])
}
