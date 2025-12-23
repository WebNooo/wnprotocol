package client

import (
	"fmt"
	"wnprotocol/internal/wnp/packets/packet_test"
	"wnprotocol/pkg/wnp"
	"wnprotocol/pkg/wnp/client"
)


func Client() {
	client := client.NewWNPClient(client.WNPClientOptions{
		Hostname: "localhost",
		Port: "8080",
	})
	err := client.Connect()
	if err != nil {
		fmt.Println("Error connecting to server:", err)
		return
	}

	PacketsHandler(client)

	client.Send(wnp.PacketId(1), packet_test.TestPayload{Message: fmt.Sprintf("Hello, Server! %d", 1)})
	 
	err = client.Listen()
	if err != nil {
		fmt.Println("Error listening to server:", err)
		return
	}



	//fmt.Println("Connected to server")

	//counter := 0


	//return
		//for {
		//	counter++
		//	client.Send(wnp.PacketId(1), packet_test.TestPayload{Message: fmt.Sprintf("Hello, Server! %d", counter)})
		//	fmt.Println("Packet sent: ", counter)


		//	//message, err := client.Receive()
		//	//if err != nil {
		//	//	fmt.Println("Error receiving message:", err)
		//	//	return
		//	//}
		//	//fmt.Println("Received message:", message)

		//	time.Sleep(1 * time.Second)
		//}

}