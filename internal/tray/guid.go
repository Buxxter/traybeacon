package tray

import (
	"crypto/sha1"
	"encoding/binary"

	"github.com/buxxter/traybeacon/internal/win32"
)

// guidNamespace is the RFC 4122 DNS namespace.
var guidNamespace = [16]byte{
	0x6b, 0xa7, 0xb8, 0x10, 0x9d, 0xad, 0x11, 0xd1,
	0x80, 0xb4, 0x00, 0xc0, 0x4f, 0xd4, 0x30, 0xc8,
}

// GUIDFor returns a stable UUIDv5 for a tracker name, so that the shell keeps
// the position of the icon between runs and Explorer restarts.
func GUIDFor(name string) win32.GUID {
	h := sha1.New()
	h.Write(guidNamespace[:])
	h.Write([]byte("traybeacon/" + name))
	sum := h.Sum(nil)

	var guid win32.GUID
	guid.Data1 = binary.BigEndian.Uint32(sum[0:4])
	guid.Data2 = binary.BigEndian.Uint16(sum[4:6])
	guid.Data3 = uint16(sum[6])<<8 | uint16(sum[7])
	guid.Data3 = (guid.Data3 & 0x0fff) | 0x5000
	guid.Data4[0] = (sum[8] & 0x3f) | 0x80
	copy(guid.Data4[1:], sum[9:16])
	return guid
}
