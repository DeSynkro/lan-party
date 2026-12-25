package group

import (
	"slices"
	"testing"
)

func FuzzParsePorts(f *testing.F) {
	for _, seed := range []string{
		"",
		"25565",
		"2456-2458",
		"1-8",
		"1-9",
		"25565,25565",
		" 80 , 443 ",
		"1-65535",
		"0",
		"99999",
		"1-",
		"-1",
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, in string) {
		ports, err := ParsePorts(in)
		if err != nil {
			return
		}
		if len(ports) == 0 || len(ports) > MaxPorts {
			t.Fatalf("ParsePorts(%q) returned %d ports", in, len(ports))
		}
		for i, port := range ports {
			if port < 1 || port > 65535 {
				t.Fatalf("ParsePorts(%q) returned out-of-range port %d", in, port)
			}
			if i > 0 && port <= ports[i-1] {
				t.Fatalf("ParsePorts(%q) returned unsorted or duplicate ports: %v", in, ports)
			}
		}
		again, err := ParsePorts(FormatPorts(ports))
		if err != nil {
			t.Fatalf("ParsePorts(FormatPorts(%v)): %v", ports, err)
		}
		if !slices.Equal(again, ports) {
			t.Fatalf("ParsePorts round trip = %v, want %v", again, ports)
		}
	})
}
