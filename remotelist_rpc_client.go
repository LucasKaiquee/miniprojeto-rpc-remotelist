package main

import (
	"fmt"
	remotelist "ifpb/remotelist/pkg"
	"net/rpc"
)

func main() {
	client, err := rpc.Dial("tcp", ":5000")
	if err != nil {
		fmt.Print("dialing:", err)
	}

	var reply bool
	var reply_i int

	client.Call("Repository.Append", remotelist.AppendArgs{ListID: 1, Value: 10}, &reply)
	client.Call("Repository.Append", remotelist.AppendArgs{ListID: 1, Value: 20}, &reply)
	client.Call("Repository.Append", remotelist.AppendArgs{ListID: 1, Value: 30}, &reply)

	client.Call("Repository.Append", remotelist.AppendArgs{ListID: 2, Value: 100}, &reply)
	client.Call("Repository.Append", remotelist.AppendArgs{ListID: 2, Value: 200}, &reply)

	err = client.Call("Repository.Remove", remotelist.RemoveArgs{ListID: 1}, &reply_i)
	if err != nil {
		fmt.Print("Error:", err)
	} else {
		fmt.Println("Elemento retirado de list1:", reply_i)
	}

	var size uint32
	err = client.Call("Repository.Size", remotelist.SizeArgs{ListID: 2}, &size)
	if err != nil {
		fmt.Println("Size error:", err)
	} else {
		fmt.Println("Tamanho de list2:", size)
	}
}
