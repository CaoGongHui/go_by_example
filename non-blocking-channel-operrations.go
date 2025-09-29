package main

import (
	"fmt"
)

func main() {
	// 没有缓冲的时候, 有接受必须要有发送,反之亦然,否则就会阻塞
	// 可以将通道改成缓冲的
	// 	messages := make(chan string, 1)
	messages := make(chan string, 1)
	signal := make(chan bool)

	select {
	case msg := <-messages:
		fmt.Println("received message", msg)
	default:
		fmt.Println("no message received")
	}

	msg := "hi"
	select {
	case messages <- msg:
		fmt.Println("sent message", msg)
	default:
		fmt.Println("no message sent")
	}

	select {
	case msg := <-messages:
		fmt.Println("received message", msg)
	case sig := <-signal:
		fmt.Println("received signal", sig)
	default:
		fmt.Println("no activity")
	}
}
