package service

import (
	"fmt"
	"net"
	"strconv"
)

const (
	defaultXrayPortRangeStart = 11080
	defaultXrayPortRangeEnd   = 11179
)

var defaultXrayReservedPorts = []int{10808, 10809, 8080, 8990}

type XrayPortAllocatorOptions struct {
	RangeStart    int
	RangeEnd      int
	ReservedPorts []int
	PortChecker   func(host string, port int) bool
}

type XrayPortAllocator struct {
	rangeStart int
	rangeEnd   int
	reserved   map[int]struct{}
	checker    func(host string, port int) bool
}

func NewXrayPortAllocator(opts XrayPortAllocatorOptions) *XrayPortAllocator {
	rangeStart := opts.RangeStart
	if rangeStart <= 0 {
		rangeStart = defaultXrayPortRangeStart
	}
	rangeEnd := opts.RangeEnd
	if rangeEnd <= 0 {
		rangeEnd = defaultXrayPortRangeEnd
	}

	reservedPorts := opts.ReservedPorts
	if len(reservedPorts) == 0 {
		reservedPorts = defaultXrayReservedPorts
	}

	reserved := make(map[int]struct{}, len(reservedPorts))
	for _, port := range reservedPorts {
		reserved[port] = struct{}{}
	}

	checker := opts.PortChecker
	if checker == nil {
		checker = defaultXrayPortChecker
	}

	return &XrayPortAllocator{
		rangeStart: rangeStart,
		rangeEnd:   rangeEnd,
		reserved:   reserved,
		checker:    checker,
	}
}

func (a *XrayPortAllocator) Allocate(host string, preferred *int, existingPorts []int) (int, error) {
	if a == nil {
		return 0, fmt.Errorf("nil allocator")
	}
	if host == "" {
		host = "127.0.0.1"
	}

	existing := make(map[int]struct{}, len(existingPorts))
	for _, port := range existingPorts {
		existing[port] = struct{}{}
	}

	isAvailable := func(port int) bool {
		if _, ok := a.reserved[port]; ok {
			return false
		}
		if _, ok := existing[port]; ok {
			return false
		}
		return a.checker(host, port)
	}

	if preferred != nil {
		if _, ok := a.reserved[*preferred]; ok {
			return 0, fmt.Errorf("preferred port %d is reserved", *preferred)
		}
		if _, ok := existing[*preferred]; ok {
			return 0, fmt.Errorf("preferred port %d is already allocated", *preferred)
		}
		if !a.checker(host, *preferred) {
			return 0, fmt.Errorf("preferred port %d is occupied", *preferred)
		}
		return *preferred, nil
	}

	for port := a.rangeStart; port <= a.rangeEnd; port++ {
		if isAvailable(port) {
			return port, nil
		}
	}

	return 0, fmt.Errorf("no free xray ports available in %d-%d", a.rangeStart, a.rangeEnd)
}

func defaultXrayPortChecker(host string, port int) bool {
	ln, err := net.Listen("tcp", net.JoinHostPort(host, strconv.Itoa(port)))
	if err != nil {
		return false
	}
	_ = ln.Close()
	return true
}
