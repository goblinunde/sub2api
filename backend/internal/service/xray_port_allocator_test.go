package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestXrayPortAllocator_RejectsReservedPreferredPort(t *testing.T) {
	allocator := NewXrayPortAllocator(XrayPortAllocatorOptions{})
	preferred := 10808

	_, err := allocator.Allocate("127.0.0.1", &preferred, nil)
	require.Error(t, err)
	require.ErrorContains(t, err, "reserved")
}

func TestXrayPortAllocator_SkipsOccupiedAndExistingPorts(t *testing.T) {
	allocator := NewXrayPortAllocator(XrayPortAllocatorOptions{
		RangeStart: 11080,
		RangeEnd:   11082,
		PortChecker: func(host string, port int) bool {
			return port != 11080
		},
	})

	port, err := allocator.Allocate("127.0.0.1", nil, []int{11081})
	require.NoError(t, err)
	require.Equal(t, 11082, port)
}

func TestXrayPortAllocator_AcceptsPreferredCustomPort(t *testing.T) {
	allocator := NewXrayPortAllocator(XrayPortAllocatorOptions{
		PortChecker: func(host string, port int) bool { return true },
	})
	preferred := 12080

	port, err := allocator.Allocate("127.0.0.1", &preferred, []int{12081})
	require.NoError(t, err)
	require.Equal(t, 12080, port)
}
