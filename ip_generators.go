package main

import (
	cryptoRand "crypto/rand"
	"fmt"
	mathBig "math/big"
	mathRand "math/rand/v2"
)

func ipv4Octet(randType string) (int, error) {
	switch randType {
	case "crypto":
		number, err := cryptoRand.Int(cryptoRand.Reader, mathBig.NewInt(256));
		if err != nil {
			return 0, err
		}
		return int(number.Int64()), err
	case "math":
		return mathRand.IntN(256), nil
	default:
		return 0, fmt.Errorf("unknown randType: %q", randType)
	}
}

func OptIpv4Address(randType string) (string, error) {
	var ipv4Octets [4]int
	for i := range ipv4Octets {
		number, err := ipv4Octet(randType)
		if err != nil {
			return "", fmt.Errorf("generating octet %d: %w", i, err)
		}
		ipv4Octets[i] = number
	}

	return fmt.Sprintf("%03d.%03d.%03d.%03d", ipv4Octets[0], ipv4Octets[1], ipv4Octets[2],ipv4Octets[3]), nil
}

func ipv6Hexadectet(randType string) (int, error) {
	switch randType {
	case "crypto":
		number, err := cryptoRand.Int(cryptoRand.Reader, mathBig.NewInt(65536));
		if err != nil {
			return 0, err
		}
		return int(number.Int64()), err
	case "math":
		return mathRand.IntN(256), nil
	default:
		return 0, fmt.Errorf("unknown randType: %q", randType)
	}
}

func OptIpv6Address(randType string) (string, error) {
	var ipv6Hexadectets [8]int
	for i := range ipv6Hexadectets {
		number, err := ipv6Hexadectet(randType)
		if err != nil {
			return "", fmt.Errorf("generating hexadectet %d: %w", i, err)
		}
		ipv6Hexadectets[i] = number
	}
	return fmt.Sprintf("%04x:%04x:%04x:%04x:%04x:%04x:%04x:%04x",
	                   ipv6Hexadectets[0], 
	                   ipv6Hexadectets[1],
					   ipv6Hexadectets[2],
					   ipv6Hexadectets[3],
					   ipv6Hexadectets[4],
					   ipv6Hexadectets[5],
					   ipv6Hexadectets[6],
	                   ipv6Hexadectets[7],
					), nil
}