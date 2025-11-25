package main

import (
	"fmt"
	remotelist "ifpb/remotelist/pkg"
	"net"
	"net/rpc"
)

func main() {
	repo := remotelist.NewRepository()
	rpcs := rpc.NewServer()
	rpcs.Register(repo)
	l, e := net.Listen("tcp", "[localhost]:5000")
	defer l.Close()
	if e != nil {
		fmt.Println("listen error:", e)
	}
	for {
		conn, err := l.Accept()
		if err == nil {
			go rpcs.ServeConn(conn)
		} else {
			break
		}
	}
}
