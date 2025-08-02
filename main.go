package main

import "net"

func main() {
	ln, err := net.Listen("tcp", ":9080")
	for {

		if err != nil {
			panic(err)
		}
		ln.Close()
	}
}
