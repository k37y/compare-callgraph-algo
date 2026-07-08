package main

import (
	"fmt"

	"golang.org/x/crypto/ssh"
)

// SSHClient interface defines a method Run that takes an address string
type SSHClient interface {
	Run(addr string)
}

// configonly type
type ConfigOnly struct {
	User string
}

// ConfigOnly type implements SSHClient interface
func (c ConfigOnly) Run(addr string) {
	cfg := &ssh.ClientConfig{User: c.User, HostKeyCallback: ssh.InsecureIgnoreHostKey()}
	fmt.Println("config ready for", cfg.User, "at", addr)
}

// FullDial type
type FullDial struct {
	User string
}

// FullDial type implements SSHClient interface
// calls ssh.Dial (CVE-2025-22869: SSH key exchange DoS)
func (f FullDial) Run(addr string) {
	cfg := &ssh.ClientConfig{User: f.User, HostKeyCallback: ssh.InsecureIgnoreHostKey()}
	ssh.Dial("tcp", addr, cfg)
}

// run function takes an SSHClient interface and calls its Run method
func run(c SSHClient, addr string) {
	c.Run(addr)
}

// logger uses SSHClient interface too, but only for logging
func logger(c SSHClient) {
	fmt.Printf("client type: %T\n", c)
}

// main function
func main() {
	// ConfigOnly is passed to run(), which does not call ssh.Dial() — FALSE POSITIVE
	run(ConfigOnly{User: "root"}, "10.0.0.10:22")

	// FullDial is passed to run(), which does not call ssh.Dial() — TRUE POSITIVE
	run(FullDial{User: "root"}, "10.0.0.10:22")

	// FullDial is passed to logger(), NOT to run()
	// RTA sees FullDial is instantiated and used as SSHClient
	// so it assumes FullDial could also reach run() — FALSE POSITIVE
	logger(FullDial{User: "root"})
}
