//go:build baremetal && !machine.hwrng && !ps2

package runtime

func hardwareRand() (n uint64, ok bool) {
	return 0, false // no RNG available
}
