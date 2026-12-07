package qpack

import (
	"io"
	"math"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestVarIntUint64BoundsAndOverflow(t *testing.T) {
	for n := byte(1); n <= 8; n++ {
		prefix := uint64((1 << n) - 1)
		for _, want := range []uint64{
			0,
			prefix - 1,
			prefix,
			(1 << 63) - 1,
			1 << 63,
			(1 << 63) + prefix,
			math.MaxUint64 - 1,
			math.MaxUint64,
		} {
			enc := appendVarInt(nil, n, want)
			got, rem, err := readVarInt(n, enc)
			require.NoError(t, err, "n=%d val=%d", n, want)
			require.Empty(t, rem)
			require.Equal(t, want, got, "n=%d val=%d", n, want)
		}
	}

	// math.MaxUint64 + 1 for n=8: 255 + 0x7fffffffffffff01 + (1<<63) overflows uint64.
	maxPlusOne := []byte{0xff, 0x81, 0xfe, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x01}
	_, rem, err := readVarInt(8, maxPlusOne)
	require.ErrorIs(t, err, errVarintOverflow)
	require.Equal(t, maxPlusOne, rem)

	// 10th continuation byte > 1 overflows bit 63 (2 << 63).
	bit63Overflow := []byte{0xff, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x02}
	_, rem, err = readVarInt(8, bit63Overflow)
	require.ErrorIs(t, err, errVarintOverflow)
	require.Equal(t, bit63Overflow, rem)

	// Overlong zero-padded continuation stream (>10 continuation bytes) must reject.
	overlong := []byte{0xff, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x00}
	_, rem, err = readVarInt(8, overlong)
	require.ErrorIs(t, err, errVarintOverflow)
	require.Equal(t, overlong, rem)

	// Truncated continuation stream must return io.ErrUnexpectedEOF.
	trunc := []byte{0xff, 0x80, 0x80}
	_, rem, err = readVarInt(8, trunc)
	require.ErrorIs(t, err, io.ErrUnexpectedEOF)
	require.Equal(t, trunc, rem)
}
