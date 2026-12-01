// This is a stub of the Loki docker logging driver. It exists only so that
// loki-release can build and package a docker plugin when running its own
// release workflows on itself. Consumers build the real driver from their own
// source.
package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	fmt.Println("This is not really the Loki docker driver, just meant to look like it.")

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
}
