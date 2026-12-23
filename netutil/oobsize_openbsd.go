//go:build openbsd

package netutil

// IPDstOOBSize is the required size of the control-message buffer for
// [net.UDPConn.ReadMsgUDP] to read the original destination on OpenBSD.
//
// TODO(f.setrakov): !! Consider calculating this const dynamically.
const IPDstOOBSize = 72
