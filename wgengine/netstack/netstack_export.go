package netstack

import "gvisor.dev/gvisor/pkg/tcpip/stack"

func (ns *Impl) ExportIPStack() *stack.Stack {
	return ns.ipstack
}
