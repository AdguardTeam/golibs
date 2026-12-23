//go:build freebsd

package netutil

// IPDstOOBSize is the required size of the control-message buffer for
// [net.UDPConn.ReadMsgUDP] to read the original destination on FreeBSD.
//
// TODO(f.setrakov): !! Consider calculating this const dynamically.
const IPDstOOBSize = 96
